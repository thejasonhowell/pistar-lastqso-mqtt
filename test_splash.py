"""Check the startup sequence and skip flag in isolated pseudo-terminals."""
import os
import tempfile
import pexpect

with tempfile.TemporaryDirectory() as home:
    for args, label in [([], 'CLASSIC'), (['-T'], 'INTERACTIVE')]:
        for skip in (False, True):
            p = pexpect.spawn('./lastqso', ['--demo'] + args + (['--no-splash'] if skip else []),
                              dimensions=(24, 80), encoding='utf8', timeout=12,
                              env=dict(os.environ, HOME=home, TERM='xterm-256color'))
            try:
                p.expect_exact('C Original')
                assert (p.before.count('PI-STAR   /   '+label) >= 2) == (not skip)
                if args:
                    p.send('q')
                else:
                    p.sendcontrol('c')
                p.expect(pexpect.EOF)
            finally:
                p.close()
            assert p.exitstatus == 0
print('Classic and interactive startup passed')
