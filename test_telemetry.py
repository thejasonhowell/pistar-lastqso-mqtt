"""Exercise both layouts with a simulated local hotspot and no broker."""
import contextlib
import io
import runpy
from unittest.mock import patch

Monitor = runpy.run_path('lastqso')['Monitor']
files = {
    '/etc/mmdvmhost/MMDVM-Display.ini': 'Display=Nextion',
    '/proc/uptime': '90060.00 0',
    '/proc/loadavg': '0.10 0.20 0.30',
    '/proc/meminfo': 'MemTotal: 409600 kB\nMemAvailable: 307200 kB',
    '/sys/class/thermal/thermal_zone0/temp': '40000',
    '/etc/mmdvmhost/MMDVM-Host.ini': '[General]\nRXFrequency=430000000\nTXFrequency=430000000\nDuplex=0\n[DMR]\nEnable=1\nColorCode=2\n[P25]\nEnable=0\n',
    '/etc/pistar-os-release': 'Version: 1.2.3',
}
for tui in (False, True):
    for expanded in (False, True):
        m = Monitor()
        m.tui = tui
        m.args.info = expanded
        out = io.StringIO()
        with patch.dict(Monitor.draw.__globals__, read_local=lambda path: files.get(path, '')), \
                patch('shutil.get_terminal_size', return_value=(80, 24)), \
                patch('shutil.disk_usage', side_effect=OSError), contextlib.redirect_stdout(out):
            m.draw('DEMO')
        screen = out.getvalue()
        assert all(x in screen for x in ('104.0 F', 'RAM 25%', 'Up 1d 01h01m', '430 MHz', 'DMR CC 2'))
        assert m.enabled == 'DMR'
        assert ('Pi-Star 1.2.3' in screen) == expanded
print('Telemetry passed')
