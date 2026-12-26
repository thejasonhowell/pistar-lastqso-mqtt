"""Exercise overlapping classic and TUI history saves without a broker."""
import json, runpy, tempfile, multiprocessing
from pathlib import Path
from unittest.mock import patch

Monitor = runpy.run_path('lastqso')['Monitor']

def contact(m, call):
    m.feed({'DMR': dict(action='start', src_info=call, slot=2)})
    m.active['DMR','2']['stamp']='2026-01-01 00:00:00'
    m.feed({'DMR': dict(action='end', slot=2)})

def writer(path, index, barrier):
    m = Monitor(path)
    m.tui = bool(index%2)
    barrier.wait(timeout=30)
    contact(m,'SHARED')
    for n in range(10):
        contact(m,f'TEST{index}{n}')
        assert not m.history_error
        json.loads(path.read_text())

if __name__=='__main__':
    with tempfile.TemporaryDirectory() as d:
        path=Path(d)/'history.json'
        barrier=multiprocessing.Barrier(4)
        workers=[multiprocessing.Process(target=writer,args=(path,i,barrier)) for i in range(4)]
        for w in workers: w.start()
        for w in workers:
            w.join(60)
            assert w.exitcode==0
        rows=json.loads(path.read_text())
        assert len(rows)==len({r['call'] for r in rows})==41
        m=Monitor(path)
        with patch.object(Path,'replace',side_effect=FileNotFoundError()):
            contact(m,'RETRY')
        assert m.history_error and not list(path.parent.glob('*.tmp'))
        assert json.loads(path.read_text())==rows
        contact(m,'NEXT')
        assert not m.history_error and len(json.loads(path.read_text()))==43
        path.write_text('{')
        m=Monitor(path)
        contact(m,'SAFE')
        assert m.history_error and path.read_text()=='{'
        print('Concurrent saves, duplicate suppression, retry and invalid JSON passed')
