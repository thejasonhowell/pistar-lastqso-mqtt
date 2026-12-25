"""Exercise live terminal resizing without a broker."""
import pexpect
import sys

for interactive in (False, True):
    command = sys.argv[1] if len(sys.argv)>1 else './lastqso'
    p = pexpect.spawn(command+' --demo'+(' -T' if interactive else ''), encoding='utf8', dimensions=(24,80), timeout=12)
    try:
        p.expect_exact('>>')
        for h,w in [(12,38),(8,60),(24,80),(36,180)]:
            p.setwinsize(h,w)
            p.expect_exact('\x1b[H')
            p.expect_exact('\x1b[J')
            frame=p.before
            assert 'K9ABC' in frame or 'W9XYZ' in frame,frame
            assert ('>>' in frame)==(h>=24),frame
            assert ('Q quit' if interactive else 'Ctrl-C exits') in frame,frame
            assert frame.count('\n')<h
        if interactive:
            p.send('q')
        else:
            p.sendcontrol('c')
        p.expect(pexpect.EOF)
    finally:
        p.close()
    print('Resize passed',interactive)
