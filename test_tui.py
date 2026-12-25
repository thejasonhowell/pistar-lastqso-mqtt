import pexpect,sys
p=pexpect.spawn(sys.argv[1],encoding='utf8',timeout=12)
p.expect_exact('ON AIR')
p.expect_exact('Q quit')
p.send('v')
p.expect_exact('Q quit')
p.expect_exact('ACTIVITY')
assert 'ON AIR' not in p.before
p.send('q')
p.expect(pexpect.EOF)
p.close()
assert p.exitstatus==0
print('TUI passed')
