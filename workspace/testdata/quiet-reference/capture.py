"""From mygo-quietui, run with Pillow and a devtools build of the pinned Quiet:

/usr/bin/python3 workspace/testdata/quiet-reference/capture.py ../quiet-md /path/to/target/debug/quiet_md

The saved CSV contains only runs of changed device pixels down a blank column of
three sidebar rows. All input files, preferences, HOME, TMPDIR and PNGs are private
to this run. The original window is parked by Quiet's script driver.
"""

import csv
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

from PIL import Image

HERE = Path(__file__).resolve().parent
STEPS = '''resize 936 650
move 900 600
wait 500
row Alpha
move 900 600
wait 1000
moveat Alpha 0 0
move 900 600
wait 900
shot alpha
hoverrow Beta
wait 900
shot hover
row Cedar
move 900 600
wait 1000
shot cedar
'''


def capture(quiet, binary, output):
    rev = subprocess.check_output(['git', '-C', quiet, 'rev-parse', 'HEAD'], text=True).strip()
    if rev != 'b359a03896429bf090fc3e7f37ff188db800f3fa':
        raise ValueError(f'unexpected Quiet revision {rev}')
    bands = []
    with tempfile.TemporaryDirectory(prefix='quiet-sidebar-capture-') as tmp:
        for look in ('light', 'dark'):
            root = Path(tmp) / look
            seed, run = root / 'seed', root / 'run'
            (seed / '.quiet').mkdir(parents=True)
            (root / 'home').mkdir()
            (root / 'tmp').mkdir()
            for n, title in enumerate(('Alpha', 'Beta', 'Cedar')):
                doc = seed / (title + '.md')
                doc.write_text('# ' + title + '\n')
                stamp = 1660000000 - n * 3600
                os.utime(doc, (stamp, stamp))
            prefs = dict(appearance=look, theme='craft', english=True, language='en', motion='high',
                         seen_version='9.9.9', auto_update=False, quick_hotkey=False, telemetry=False)
            (seed / '.quiet/preferences.json').write_text(json.dumps(prefs))
            (seed / '.quiet/settings.json').write_text(json.dumps({'sidebar_width': 240}))
            steps = root / 'steps.txt'
            steps.write_text(STEPS)
            env = dict(HOME=str(root / 'home'), TMPDIR=str(root / 'tmp'), PATH=os.environ['PATH'],
                       QUIET_MD_HOME=str(seed), QUIET_MD_FOLDERS=str(root / 'folders.json'),
                       FDL_BIN=str(binary), FDL_LIB_NAME='Reference', FDL_ANIMATE='1', FDL_NOBLINK='1')
            p = subprocess.run([sys.executable, quiet / 'tools/harness/run.py', steps, seed, run], env=env, timeout=120)
            log = (run / 'log').read_text(errors='replace')
            if p.returncode:
                raise RuntimeError(log)
            found = re.search(r'devtools: moveat "Alpha" at ([\d.]+) ([\d.]+)', log)
            if not found:
                raise ValueError(log)
            x, y = map(float, found.groups())
            images = [Image.open(run / (state + '.png')).convert('RGB') for state in ('alpha', 'hover', 'cedar')]
            scale = images[0].width / 936
            # A blank column, between the row labels and trailing buttons.
            sample_x, first = round((x + 134) * scale), round(y * scale)
            for state, im in zip(('hover', 'cedar'), images[1:]):
                indices = [dy for dy in range(round(-2 * scale), round(95 * scale))
                           if im.getpixel((sample_x, first + dy)) != images[0].getpixel((sample_x, first + dy))]
                runs = []
                for dy in indices:
                    if runs and dy == runs[-1][1]:
                        runs[-1][1] += 1
                    else:
                        runs.append([dy, dy + 1])
                if len(runs) != (1 if state == 'hover' else 2):
                    raise ValueError(f'{look} {state} scanline at ({x}, {y}), {scale}x: {runs}\n{log}')
                bands += [(look, int(scale), state, lo, hi) for lo, hi in runs]
    with output.open('w', newline='') as f:
        w = csv.writer(f, lineterminator='\n')
        w.writerow(('theme', 'device_scale', 'frame', 'first_pixel', 'past_pixel'))
        w.writerows(bands)
    print(bands)


if __name__ == '__main__':
    capture(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve(), HERE / 'paint.csv')
