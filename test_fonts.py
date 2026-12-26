import contextlib, io, runpy, re
from unittest.mock import patch

app=runpy.run_path('lastqso')
for tui in (False, True):
    m=app['Monitor']()
    m.tui=tui
    m.feed({'DMR':dict(action='start',src_info='K9ABC',group='yes',dst_id=91)})
    for font in range(1,6):
        m.args.font=font
        m.args.info=True
        buf=io.StringIO()
        with patch('shutil.get_terminal_size',return_value=(80,24)),contextlib.redirect_stdout(buf):
            m.draw('DEMO')
        raw=buf.getvalue()
        s=re.sub(r'\x1b\[[0-9;]*[A-Za-z]','',raw)
        assert '38;5;46m' in raw and 'Session' in s
        assert ('>>' in s or (font==3 and '█' in s)) and ('Q quit' if tui else 'Ctrl-C exits') in s,(tui,font,s)
        if font==4: assert '░' in s
        assert len(s.splitlines())<=24
with patch('subprocess.run') as run:
    run.return_value.stdout='ABC\nXYZ\n'
    fn=app['figlet_rows']
    assert fn('ABC','shadow')==fn('ABC','shadow')==('ABC','XYZ')
    assert run.call_count==1 and run.call_args.kwargs['input']=='ABC\n'
print('Both font layouts and FIGlet cache passed')
