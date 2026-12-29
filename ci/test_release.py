"""Offline release checks. No network, registry credentials or GitHub writes."""
import base64
import hashlib
import io
import os
import tarfile
import unittest
from unittest.mock import patch

import release as r

HEAD = '1' * 40
PREFIX = 'rattle_lz4_block-0.1.6'
DATA = b'archive'
DIGEST = hashlib.sha256(DATA).hexdigest()
ASSET = dict(name=PREFIX + '.tar.gz', size=len(DATA), state='uploaded',
             digest='sha256:' + DIGEST)


def sample(names, mode=0o644, kind=tarfile.REGTYPE):
    out = io.BytesIO()
    with tarfile.open(fileobj=out, mode='w:gz', pax_headers={'comment': HEAD}) as tar:
        root = tarfile.TarInfo(PREFIX)
        root.type = tarfile.DIRTYPE
        tar.addfile(root)
        for name in names:
            info = tarfile.TarInfo(PREFIX + '/' + name)
            info.size, info.mode, info.type = len(DATA), mode, kind
            tar.addfile(info, io.BytesIO(DATA))
    return out.getvalue()


class Checks(unittest.TestCase):
    def test_input(self):
        for v in ('v0.1.5', '../tag', '0.1', '0.01.5', '1.2.3\n', '1.2.3;echo'):
            with self.assertRaises(ValueError):
                r.source_for(v, HEAD)

    def test_latest_ci(self):
        run = dict(head_sha=HEAD, head_repository={'id': 1503308665}, event='push',
                   head_branch='main', status='completed', conclusion='success', run_number=1, html_url='CI')
        with patch.object(r, 'api') as api:
            api.return_value = {'workflow_runs': [run]}
            r.green(HEAD, 'push')
            for invalid in ([], [dict(run, head_sha='2'*40)], [dict(run, head_branch='other')],
                            [run, dict(run, run_number=2, conclusion=None)],
                            [run, dict(run, run_number=2, conclusion='failure')]):
                api.return_value = {'workflow_runs': invalid}
                with self.assertRaises(ValueError):
                    r.green(HEAD, 'push')

    def test_export(self):
        r.check_export('HEAD')

    def test_archive(self):
        names = sorted(r.LIBRARY)
        index = b''.join(b'100644 blob oid\t' + name.encode() + b'\0'
                         for name in names + ['docs/measurements/data.csv', 'ci/check.sh'])
        with patch.object(r, 'git', side_effect=lambda op, *args: index if op == 'ls-tree' else DATA):
            data = sample(names)
            r.verify(data, PREFIX, HEAD)
            for bad in (sample(names + ['LICENSE']), sample(names + ['../file']),
                        sample(names + ['docs/measurements/data.csv']), sample(names + ['ci/check.sh']),
                        sample(names + ['src/extra.rt']), sample(names + ['docs/'], kind=tarfile.DIRTYPE),
                        sample(names[:-1]), sample([n for n in names if n != 'NOTICE']),
                        sample(names, mode=0o755), sample(names, kind=tarfile.SYMTYPE)):
                with self.assertRaises(ValueError):
                    r.verify(bad, PREFIX, HEAD)
            with self.assertRaises(ValueError):
                r.verify(data, PREFIX, '2'*40)

    def test_no_toolchain_in_source_archive(self):
        for name in ('vendor/rattle/BUILD.bazel', 'packaging/debian/build-deb.sh',
                     'dist/rattle.DEB', 'delivery/decoder.tar.xz'):
            index = b'100644 blob oid\t' + name.encode() + b'\0'
            with self.subTest(name=name), patch.object(r, 'git', return_value=index):
                with self.assertRaisesRegex(ValueError, 'Unexpected distribution file'):
                    r.verify(sample([name]), PREFIX, HEAD)

    def test_frozen_script_requires_exact_archive_and_blob(self):
        name = 'packaging/debian/build-deb.sh'
        index = b'100644 blob oid\t' + name.encode() + b'\0'
        data = sample([name])
        with patch.object(r, 'SOURCE', HEAD), patch.object(r, 'FIRST', '0.1.6'), \
                patch.object(r, 'git', side_effect=[index, DATA, index, b'changed', index]):
            with patch.object(r, 'SHA256', hashlib.sha256(data).hexdigest()):
                r.verify(data, PREFIX, HEAD)
                with self.assertRaisesRegex(ValueError, 'Changed file'):
                    r.verify(data, PREFIX, HEAD)
            with self.assertRaisesRegex(ValueError, 'Unexpected distribution file'):
                r.verify(data, PREFIX, HEAD)

    def test_reject_package_before_reserving_a_version(self):
        with patch.dict(os.environ, GITHUB_RUN_ATTEMPT='1'), \
                patch.object(r, 'api', side_effect=[[], {'artifacts': []}]) as api, \
                patch.object(r.subprocess, 'check_output', return_value=b'{"versions":[]}'), \
                patch.object(r, 'git', side_effect=[b'', b'package.deb\0']):
            with self.assertRaisesRegex(ValueError, 'Unexpected distribution file'):
                r.package('0.1.6', PREFIX, HEAD)
            self.assertEqual(api.call_count, 2)

    def test_frozen_release_never_repackages(self):
        with patch.object(r, 'api', side_effect=[[dict(draft=True, id=r.DRAFT, tag_name='v0.1.5',
                     target_commitish=r.SOURCE)], dict(sha=r.BLOB, encoding='base64', content='YQ==')]), \
                patch.object(r.subprocess, 'check_output', return_value=b'{"versions":[]}'), \
                patch.object(r, 'git') as git, self.assertRaisesRegex(ValueError, 'Wrong 0.1.5'):
            r.package(r.FIRST, 'rattle_lz4_block-0.1.5', r.SOURCE)
        git.assert_not_called()

    def test_no_second_package(self):
        with patch.dict(os.environ, GITHUB_RUN_ATTEMPT='1'), \
                patch.object(r, 'api', side_effect=[[], {'artifacts': [{'id': 1}]}]), \
                patch.object(r.subprocess, 'check_output', return_value=b'{"versions":[]}'), \
                patch.object(r, 'git') as git, self.assertRaisesRegex(ValueError, 'reserved'):
            r.package('0.1.6', PREFIX, HEAD)
        git.assert_not_called()

    def test_refuse_overwrite(self):
        for assets in ([], [ASSET, ASSET], [dict(ASSET, digest='bad')],
                       [dict(ASSET, name='other')], [dict(ASSET, state='starter')]):
            with self.assertRaises(ValueError):
                r.check_asset(assets, ASSET['name'], DATA, DIGEST)

    def test_main_advanced(self):
        tip = '2' * 40
        def git(op, *args):
            if op == 'rev-parse':
                return HEAD.encode()
            return b'module(name = "rattle_lz4_block", version = "0.1.6")'
        def api(path):
            return {'branches/main': {'commit': {'sha': tip}},
                    f'compare/{HEAD}...{tip}': {'status': status},
                    'git/matching-refs/tags/v0.1.6': []}[path]
        with patch.object(r, 'api', api), patch.object(r, 'git', git), patch.object(r, 'green'):
            status = 'ahead'
            self.assertEqual(r.source_for('0.1.6', HEAD, publishing=True), HEAD)
            with self.assertRaises(ValueError):
                r.source_for('0.1.6', HEAD)
            status = 'diverged'
            with self.assertRaises(ValueError):
                r.source_for('0.1.6', HEAD, publishing=True)

    @patch.dict(os.environ, GITHUB_RUN_ATTEMPT='1', GITHUB_RUN_ID='9')
    def test_draft_outlives_artifact(self):
        drafts = []
        def api(path, method='GET', payload=None):
            if path.startswith('releases?'):
                return drafts
            if path.startswith('actions/artifacts?'):
                return {'artifacts': []}
            if method == 'POST':
                drafts.append(dict(payload, id=42))
            elif method == 'PATCH':
                drafts[0].update(payload)
            return drafts[0]
        def git(op, *args):
            if op == 'archive':
                self.assertEqual(drafts[0]['target_commitish'], HEAD)
                return DATA
            return b''
        with patch.object(r, 'api', api), patch.object(r, 'git', side_effect=git) as calls, \
                patch.object(r.subprocess, 'check_output', return_value=b'{"versions":[]}'), \
                patch.object(r, 'check_export'), patch.object(r, 'verify'):
            archive, release_id = r.package('0.1.6', PREFIX, HEAD)
            self.assertEqual(release_id, 42)
            self.assertIn(hashlib.sha256(archive).hexdigest(), drafts[0]['body'])
            calls.reset_mock()
            with self.assertRaisesRegex(ValueError, 'reserved'):
                r.package('0.1.6', PREFIX, HEAD)
            calls.assert_not_called()

    @patch.dict(os.environ, SHA256=DIGEST, RELEASE_ID='1')
    def test_publish_and_resume(self):
        integrity = 'sha256-' + base64.b64encode(bytes.fromhex(DIGEST)).decode()
        for state in ('new', 'uploaded', 'public'):
            draft = dict(tag_name='v0.1.6', target_commitish=HEAD, draft=state != 'public',
                         body=f'{PREFIX} {DIGEST} {integrity}', id=1, prerelease=False,
                         assets=[] if state == 'new' else [ASSET], html_url='release')
            writes = []

            def api(path, method='GET', payload=None):
                if method != 'GET':
                    writes.append(method)
                if path.startswith('releases/1/assets?'):
                    self.assertEqual(payload, DATA)
                    draft['assets'] = [ASSET]
                elif method == 'PATCH':
                    self.assertEqual(draft['assets'], [ASSET])
                    draft.update(payload)
                elif path == 'git/ref/tags/v0.1.6':
                    return {'object': {'sha': HEAD}}
                else:
                    self.assertEqual(path, 'releases/1')
                return draft

            with patch.object(r, 'api', api), patch.object(r.subprocess, 'check_output', return_value=DATA):
                with patch('builtins.print'):
                    r.publish('0.1.6', PREFIX, HEAD, DATA)
                self.assertEqual(writes, {'new': ['POST', 'PATCH'],
                                          'uploaded': ['PATCH'], 'public': []}[state])
                with self.assertRaises(ValueError):
                    r.publish('0.1.6', PREFIX, HEAD, b'wrong')


if __name__ == '__main__':
    unittest.main()
