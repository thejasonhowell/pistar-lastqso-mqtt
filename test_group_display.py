import runpy,re
render=runpy.run_path('lastqso')['group_display']
for width in (76,124):
    for mono in (True,False):
        rows=render('P25 static 10,91   NXDN static 10,91   D-Star startup REF030 C','DMR BM static 91 911  dynamic 10',[dict(mode='P25',target='TG 91 Example')],width,mono)
        text=re.sub(r'\x1b\[[0-9;]*m','','\n'.join(rows))
        assert text.count('>91')==1 and 'P25 static 10 >91' in text
        assert max(map(len,text.splitlines()))<=width
        assert ('\x1b' in ''.join(rows))!=mono
