import runpy,io,contextlib,os,re
from unittest.mock import patch
Monitor=runpy.run_path('lastqso')['Monitor']
m=Monitor()
for i in range(12):
    m.feed({'DMR':dict(action='start',source='rf',src_info='K9ABC Test',group='yes',dst_id=31171,slot=2)})
for w,h in [(48,12),(80,24),(120,30),(150,40)]:
    for m.tui in [False,True]:
        buf=io.StringIO()
        with patch('shutil.get_terminal_size',return_value=(w,h)),contextlib.redirect_stdout(buf):
            m.draw('DEMO')
        s=re.sub(r'\x1b\[[0-9;]*[A-Za-z]','',buf.getvalue())
        assert len(s.splitlines())<=h and max(map(len,s.splitlines()))<w
        assert 'K9ABC' in s and ('ON AIR' if m.tui else 'QSO In Progress') in s
        if w>=80: assert 'RSSI' in next(l for l in s.splitlines() if 'From' in l)
        if w==80 and m.tui: print(s)
