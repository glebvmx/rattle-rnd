"""Package the reviewed LZ4 module and publish the tested bytes from Actions."""

import base64
import gzip
import hashlib
import http.client
import io
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile

REPO = 'glebvmx/rattle-rnd'
MODULE = 'rattle_lz4_block'
# This version was already packaged and tested before release.yml existed.
FIRST = '0.1.5'
SOURCE = '5fdfae7de9def70c0ff9131015d52b8feb4e4057'
BLOB = '5199c57dc23b403ca23834d76efcfe6c402f8690'
SHA256 = 'bf1fa61d833a95829ea82f4f4b0f98b2a9881d53ee5d7588972c68b6361b1b0c'
DRAFT = 500858635

# Review changes to the export and its independent inventory together.
LIBRARY = {
    'BUILD.bazel', 'MODULE.bazel', 'LICENSE', 'NOTICE', 'src/lib.rt',
    'proofs/Invariants.antt', 'proofs/Lib.antt', 'proofs/Lz4.antt',
    'proofs/Parsing.antt', 'proofs/Takes.antt',
    'specs/Lib.antt', 'specs/Lz4.antt', 'specs/Parser.antt',
    'specs/Strict.antt', 'specs/Trace.antt', 'specs/Window.antt',
}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def git(*args):
    return subprocess.check_output(['git', *args])


def api(path, method='GET', payload=None):
    # Never forward a token on a redirect. Public download uses no credentials.
    upload = isinstance(payload, bytes)
    host = 'uploads.github.com' if upload else 'api.github.com'
    conn = http.client.HTTPSConnection(host, timeout=60)
    body = payload if upload or payload is None else json.dumps(payload).encode()
    try:
        conn.request(method, f'/repos/{REPO}/{path}', body, headers={
            'User-Agent': 'rattle-lz4-release',
            'Authorization': 'Bearer ' + os.environ['GH_TOKEN'],
            'Accept': 'application/vnd.github+json',
            'Content-Type': 'application/gzip' if upload else 'application/json',
        })
        response = conn.getresponse()
        require(response.status in (200, 201), f'{method} {path}: HTTP {response.status}')
        return json.load(response)
    finally:
        conn.close()


def green(sha, event):
    runs = api(f'actions/workflows/ci.yml/runs?event={event}&head_sha={sha}')['workflow_runs']
    require(runs, f'No CI for {sha}')
    latest = max(runs, key=lambda r: r['run_number'])
    require(latest['head_sha'] == sha and latest['head_repository']['id'] == 1503308665
            and latest['status'] == 'completed' and latest['conclusion'] == 'success' and latest['event'] == event
            and (event != 'push' or latest['head_branch'] == 'main'), f'CI not green for {sha}')
    print('Verified', latest['html_url'])


def source_for(version, head, publishing=False):
    require(re.fullmatch(r'(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)', version),
            'Use a numeric module version without v')
    require(git('rev-parse', 'HEAD').decode().strip() == head, 'Wrong checkout')
    tip = api('branches/main')['commit']['sha']
    if tip != head:
        # A retry may see later commits. Never change the run's tested revision.
        require(publishing and api(f'compare/{head}...{tip}')['status'] == 'ahead',
                'Expected the original run on main')
    green(head, 'push')
    source = SOURCE if version == FIRST else head
    if version == FIRST:
        subprocess.run(['git', 'merge-base', '--is-ancestor', source, head], check=True)
        green(source, 'pull_request')
    declaration = git('show', source + ':MODULE.bazel').decode()
    fields = re.search(r'(?ms)^module\((.*?)\)', declaration)
    require(fields and f'name = "{MODULE}"' in fields[1]
            and f'version = "{version}"' in fields[1], 'Requested version differs from MODULE.bazel')
    tags = api(f'git/matching-refs/tags/v{version}')
    for tag in tags:
        if tag['ref'] == 'refs/tags/v' + version:
            require(tag['object']['sha'] == source, 'Tag points to another revision')
    return source


def check_source_path(path):
    # Tracked LFS pointers or placeholders can look like plain text.
    name = path.lower()
    require(not name.startswith(('vendor/', 'packaging/debian/'))
            and not name.endswith(('.deb', '.rpm', '.exe', '.tar.xz')),
            f'Unexpected distribution file {path}')


def check_export(source):
    """Check Git attributes before reserving the only build of this version."""
    paths = git('ls-tree', '-rz', '--name-only', source).decode().split('\0')[:-1]
    for path in paths:
        check_source_path(path)
    attrs = git('check-attr', '--source=' + source, '-z', 'export-ignore', '--',
                *paths, 'src', 'specs', 'proofs').decode().split('\0')[:-1]
    exported = {path for path, value in zip(attrs[::3], attrs[2::3]) if value != 'set'}
    require(exported == LIBRARY | {'src', 'specs', 'proofs'}, 'Wrong library export')


def verify(data, prefix, source):
    """Check every path, type, executable flag and Git blob before extraction."""
    # The exact 0.1.5 source archive contains a historical packaging script.
    # Its mode and bytes still have to match the pinned Git tree below.
    frozen = (source == SOURCE and prefix == MODULE + '-' + FIRST
              and hashlib.sha256(data).hexdigest() == SHA256)
    expected = {}
    for row in git('ls-tree', '-rz', source).split(b'\0'):
        if not row:
            continue
        meta, path = row.decode().split('\t', 1)
        mode, kind, oid = meta.split()
        require(kind == 'blob' and mode in ('100644', '100755'), path)
        if not (frozen and path == 'packaging/debian/build-deb.sh'):
            check_source_path(path)
        if not frozen:
            if path not in LIBRARY:
                continue
            require(mode == '100644', f'Executable library file {path}')
        expected[prefix + '/' + path] = (mode, oid)
    if not frozen:
        require(len(expected) == len(LIBRARY), 'Incomplete library tree')
    dirs = {prefix, prefix + '/specs', prefix + '/proofs', prefix + '/src'}
    with tarfile.open(fileobj=io.BytesIO(data), mode='r:gz') as archive:
        require(archive.pax_headers.get('comment') == source, 'Wrong archive commit')
        for item in archive:
            path = item.name
            if item.isdir():
                require(path.split('/')[0] == prefix and '..' not in path.split('/'), path)
                if not frozen:
                    require(path in dirs, f'Unexpected directory {path}')
                    dirs.remove(path)
                continue
            require(item.isfile() and path in expected, f'Unexpected archive member {path}')
            mode, oid = expected.pop(path)
            require(bool(item.mode & 0o111) == (mode == '100755'), path)
            if not frozen:
                require(item.size <= 1048576 and not item.mode & 0o7000, path)
            content = archive.extractfile(item).read()
            require(not content.startswith(b'version https://git-lfs.github.com/spec/v1'), path)
            require(b'\0' not in content and (mode != '100755' or content.startswith(b'#!')), path)
            content.decode('utf-8')
            require(content == git('cat-file', 'blob', oid), f'Changed file {path}')
    require(not expected, 'Archive omits required files')


def releases_for(version):
    matches = []
    page = 1
    while True:
        batch = api(f'releases?per_page=100&page={page}')
        matches.extend(r for r in batch if r['tag_name'] == 'v' + version)
        if len(batch) < 100:
            return matches
        page += 1


def package(version, prefix, source):
    matches = releases_for(version)
    if version == FIRST:
        require(len(matches) == 1 and matches[0]['draft'] and matches[0]['id'] == DRAFT
                and matches[0]['target_commitish'] == source, 'Expected the original 0.1.5 draft')
    else:
        require(not matches, 'Version already reserved. Reuse the original release run')
    registry = subprocess.check_output([
        'curl', '-qfsSL', '--max-time', '30',
        f'https://rattle.onle.gs/modules/{MODULE}/metadata.json'])
    require(version not in json.loads(registry)['versions'], 'Version already in registry')
    if version == FIRST:
        release_id = DRAFT
        blob = api('git/blobs/' + BLOB)
        require(blob['sha'] == BLOB and blob['encoding'] == 'base64', 'Wrong imported blob')
        data = base64.b64decode(blob['content'])
        require(hashlib.sha256(data).hexdigest() == SHA256, 'Wrong 0.1.5 archive')
    else:
        # Once stored, rerun only failed jobs of that run, never repackage.
        require(os.environ['GITHUB_RUN_ATTEMPT'] == '1', 'Reuse the original package job')
        previous = api(f'actions/artifacts?name=source-{version}')['artifacts']
        require(not previous and not git('tag', '-l', 'v' + version),
                'Version already reserved. Reuse the original release run')
        check_export(source)
        # Keep this reservation even after Actions artifacts or runs expire.
        run = os.environ['GITHUB_RUN_ID']
        link = f'[Release run](https://github.com/{REPO}/actions/runs/{run})'
        draft = api('releases', 'POST', dict(tag_name='v' + version, target_commitish=source,
                    name=MODULE + ' ' + version, draft=True, body=link))
        require(draft['draft'] and draft['target_commitish'] == source
                and draft['tag_name'] == 'v' + version, 'Draft reservation failed')
        release_id = draft['id']
        tree = git('archive', '--format=tar', '--prefix=' + prefix + '/', source)
        data = gzip.compress(tree, compresslevel=9, mtime=0)
    verify(data, prefix, source)
    if version != FIRST:
        digest = hashlib.sha256(data).hexdigest()
        integrity = 'sha256-' + base64.b64encode(bytes.fromhex(digest)).decode()
        body = (f'[Changes](https://github.com/{REPO}/blob/{source}/CHANGELOG.md) · '
                f'[Source](https://github.com/{REPO}/tree/{source}) · {link}\n\n'
                f'- SHA-256 `{digest}`\n- Integrity `{integrity}`\n- Strip prefix `{prefix}`')
        api(f'releases/{release_id}', 'PATCH', {'body': body})
    return data, release_id


def check_asset(assets, filename, data, digest):
    require(len(assets) == 1, 'Expected exactly one source asset')
    asset = assets[0]
    require(asset['name'] == filename and asset['state'] == 'uploaded'
            and asset['size'] == len(data) and asset['digest'] == 'sha256:' + digest,
            'Release asset mismatch. Refusing to replace it')


def publish(version, prefix, source, data):
    digest = hashlib.sha256(data).hexdigest()
    require(digest == os.environ['SHA256'] and (version != FIRST or digest == SHA256),
            'Consumer and publisher archive digests differ')
    tag, filename = 'v' + version, prefix + '.tar.gz'
    integrity = 'sha256-' + base64.b64encode(bytes.fromhex(digest)).decode()
    release_id = int(os.environ['RELEASE_ID'])
    require(version != FIRST or release_id == DRAFT, 'Wrong 0.1.5 draft')
    path = f'releases/{release_id}'
    release = api(path)
    require(release['id'] == release_id and release['tag_name'] == tag
            and release['target_commitish'] == source and not release['prerelease']
            and all(s in release['body'] for s in (digest, integrity, prefix)),
            'Release target or pin mismatch')
    if release['draft']:
        if not release['assets']:
            api(path + '/assets?name=' + filename, 'POST', data)
        current = api(path)
        require(current['draft'] and current['tag_name'] == tag
                and current['target_commitish'] == source and current['body'] == release['body']
                and not current['prerelease'],
                'Draft changed during upload')
        check_asset(current['assets'], filename, data, digest)
        release = api(path, 'PATCH', {'draft': False, 'make_latest': 'true'})
    require(not release['draft'] and release['tag_name'] == tag, 'Publication failed')
    check_asset(release['assets'], filename, data, digest)
    require(api('git/ref/tags/' + tag)['object']['sha'] == source, 'Published tag changed')
    public = subprocess.check_output([
        'curl', '-qfsSL', '--retry', '5', '--retry-all-errors', '--max-time', '60',
        f'https://github.com/{REPO}/releases/download/{tag}/{filename}'])
    require(public == data, 'Public download differs from the tested archive')
    print(release['html_url'], filename, digest, integrity, prefix, sep='\n')


def main():
    if sys.argv[1] == 'verify-archive':
        path, prefix, sha = sys.argv[2:]
        require(git('rev-parse', 'HEAD').decode().strip() == sha, 'Wrong checkout')
        verify(Path(path).read_bytes(), prefix, sha)
        return
    version = os.environ['VERSION']
    source = source_for(version, os.environ['GITHUB_SHA'], publishing=sys.argv[1] == 'publish')
    prefix = MODULE + '-' + version
    target = Path('dist', prefix + '.tar.gz')
    if sys.argv[1] == 'package':
        data, release_id = package(version, prefix, source)
        target.parent.mkdir(exist_ok=True)
        target.write_bytes(data)
        digest = hashlib.sha256(data).hexdigest()
        print(source, target, digest)
        with open(os.environ['GITHUB_OUTPUT'], 'a') as output:
            print('sha256=' + digest, file=output)
            print('release_id=' + str(release_id), file=output)
    elif sys.argv[1] == 'publish':
        publish(version, prefix, source, target.read_bytes())
    else:
        raise ValueError('Use package or publish')


if __name__ == '__main__':
    main()
