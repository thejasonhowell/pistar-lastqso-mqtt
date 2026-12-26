"""Check both keyboard paths in a disposable home without radio access."""
import os, tempfile, pexpect
with tempfile.TemporaryDirectory() as home:
    for tui in (False,True):
        p=pexpect.spawn('./lastqso',['--demo','--theme','original']+(['-T'] if tui else []),
                        encoding='utf8',env=dict(os.environ,HOME=home),timeout=8)
        try:
            p.expect_exact('C Original')
            p.send('\x1b[C')
            p.expect_exact('C Original')
            for name,ink in [('Phosphor',46),('Amber',214),('Ocean',45),('Violet',213),('Ice',117),('Original',None)]:
                p.send('c')
                p.expect_exact('C '+name)
                if ink:
                    assert '38;5;'+str(ink)+'m' in p.before
            if tui:
                p.send('q')
            else:
                p.sendcontrol('c')
            p.expect(pexpect.EOF)
        finally:
            p.close()
        assert p.exitstatus==0
        print('Color cycle passed',tui)
    from pathlib import Path
    stub=Path(home)/'mosquitto_sub'
    stub.write_text('#!/bin/sh\nexec sleep 30\n')
    stub.chmod(0o700)
    for flags,initial,changes in [([], 'Original', ['Phosphor']), (['-T'],'Original',['Phosphor','Amber']),([], 'Phosphor',[]),(['-T'],'Amber',[])]:
        p=pexpect.spawn('./lastqso',flags,env=dict(os.environ,HOME=home,PATH=home+os.pathsep+os.environ['PATH']),encoding='utf8',timeout=8)
        try:
            p.expect_exact('C '+initial)
            for name in changes:
                p.send('C')
                p.expect_exact('C '+name)
            if flags:
                p.send('q')
            else:
                p.sendcontrol('c')
            p.expect(pexpect.EOF)
        finally:
            p.close()
        assert p.exitstatus==0
    print('Separate preferences passed')
