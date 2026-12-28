"""Offline release checks. No network, registry credentials or GitHub writes."""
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

    def test_archive(self):
        index = b'100644 blob oid\tfile\0'
        with patch.object(r, 'git', side_effect=lambda op, *args: index if op == 'ls-tree' else DATA):
            data = sample(['file'])
            r.verify(data, PREFIX, HEAD)
            for bad in (sample(['file', 'file']), sample(['../file']), sample([]),
                        sample(['file'], mode=0o755), sample(['file'], kind=tarfile.SYMTYPE)):
                with self.assertRaises(ValueError):
                    r.verify(bad, PREFIX, HEAD)
            with self.assertRaises(ValueError):
                r.verify(data, PREFIX, '2'*40)

    def test_frozen_release_never_repackages(self):
        with patch.object(r, 'api', side_effect=[[], {'sha': r.BLOB, 'encoding': 'base64',
                                                     'content': 'YQ=='}]), \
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

    @patch.dict(os.environ, SHA256=DIGEST)
    def test_publish_and_resume(self):
        quiet = patch('builtins.print')
        quiet.start()
        self.addCleanup(quiet.stop)
        for state in ('new', 'uploaded', 'public'):
            draft = None
            writes = []

            def api(path, method='GET', payload=None):
                nonlocal draft
                if method != 'GET':
                    writes.append(method)
                if path == 'releases?per_page=100':
                    return [draft] if draft else []
                if path == 'releases':
                    draft = dict(payload, id=1, assets=[], prerelease=False, html_url='release')
                elif path.startswith('releases/1/assets?'):
                    self.assertEqual(payload, DATA)
                    draft['assets'] = [ASSET]
                elif method == 'PATCH':
                    self.assertEqual(draft['assets'], [ASSET])
                    draft.update(payload)
                elif path == 'git/ref/tags/v0.1.6':
                    return {'object': {'sha': HEAD}}
                return draft

            with patch.object(r, 'api', api), patch.object(r.subprocess, 'check_output', return_value=DATA):
                if state != 'new':
                    r.publish('0.1.6', PREFIX, HEAD, DATA)
                    self.assertEqual(writes, ['POST', 'POST', 'PATCH'])
                    writes.clear()
                    draft['draft'] = state == 'uploaded'
                r.publish('0.1.6', PREFIX, HEAD, DATA)
                self.assertEqual(writes, {'new': ['POST', 'POST', 'PATCH'],
                                          'uploaded': ['PATCH'], 'public': []}[state])
                with self.assertRaises(ValueError):
                    r.publish('0.1.6', PREFIX, HEAD, b'wrong')


if __name__ == '__main__':
    unittest.main()
