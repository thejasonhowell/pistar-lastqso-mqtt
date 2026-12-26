import runpy
from unittest.mock import patch
app=runpy.run_path('lastqso')
files={
 '/etc/mmdvmhost/MMDVM-Host.ini':'[General]\nId=123\n[DMR]\nEnable=1\n[P25]\nEnable=1\n[NXDN]\nEnable=0\n[D-Star]\nEnable=1',
 '/etc/dmrclients/DMRGateway.ini':'[DMR Network 1]\nName=BM_test\nEnabled=1\nId=12345',
 '/etc/p25clients/P25Gateway.ini':'[Network]\nStatic=91, 93',
 '/etc/nxdnclients/NXDNGateway.ini':'[Network]\nStatic=99',
 '/etc/dstarclients/DStarGateway.ini':'[Repeater 1]\nEnabled=1\nReflectorAtStartup=1\nReflector=REF030 C'}
with patch.dict(app['local_groups'].__globals__, read_local=lambda path: files.get(path,'')):
    assert app['local_groups']()==('P25 static 91,93   D-Star startup REF030 C','12345')
assert app['profile_text'](dict(staticSubscriptions=[dict(talkgroup='91')],dynamicSubscriptions=[dict(talkgroup=93)],autoStatic=dict(talkgroup=9)))=='DMR BM static 91  dynamic 93  autoStatic 9'
