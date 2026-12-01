"""Capture folder material pixels from the parked macOS Quiet development app.

Folder artwork copyright 2026 s1dashu, licensed under MIT (../../../LICENSE).
The capture uses https://github.com/s1dashu/quiet-md at the revision below.
In that checkout, build into a temporary directory with
    work=$(mktemp -d)
    CARGO_TARGET_DIR="$work/target" cargo build --locked --bin quiet_md \
        --features devtools,gpui_platform/runtime_shaders
From the Go module, with Pillow and a 2x display, run
    /usr/bin/python3 folder/testdata/reference/capture.py ../quiet-md "$work/target/debug/quiet_md"

The four atlas columns follow the real pointer through rest, hover, a held
card and its arrival just after release. Light and dark occupy successive
rows. Each retained pixel averages a 2x2 block from an upstream screenshot.
The origin of each 200x240pt card is (12,12) in its 224x272 tile. Clear pixels
exclude chrome, labels, controls and unsampled areas. The patch on the front
page is a generated black-and-white chart. Ghost lines and folder materials
are painted by Quiet. Its devtools shot and burst commands supply every pixel.
"""

import argparse
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

from PIL import Image, ImageDraw

REVISION = 'b359a03896429bf090fc3e7f37ff188db800f3fa'
TILE = (224, 272)
STATES = ('rest', 'hover', 'held', 'arrival-00')
SCRIPT = '''resize 936 650
wait 350
row Project
wait 800
frame
moveat card:Box 0 0
moveat card:Box 1 1
move 910 610
wait 1600
shot rest
moveat card:Box .52 .65
wait 1400
shot hover
downat card:Loose .31 .67
wait 50
dragby 6 6
wait 50
dragby 6 6
wait 100
dragat card:Box .54 .50
wait 120
dragat card:Box .54 .50
wait 1450
shot held
upat card:Box .54 .50
burst arrival 1
wait 1400
'''


def library(root, look):
    settings = root / '.quiet'
    settings.mkdir(parents=True)
    (root / 'Project/Box').mkdir(parents=True)
    (root / '.assets').mkdir()
    chart = Image.new('RGB', (500, 800), 'white')
    ImageDraw.Draw(chart).rectangle((0, 0, 249, 799), fill='black')
    chart.save(root / '.assets/chart.png')
    paths = [('Project/', 'project'), ('Project/Box/', 'box'), ('Project/Box/A.xml', 'page-a'),
             ('Project/Box/B.xml', 'page-b'), ('Project/Box/C.xml', 'page-c'), ('Project/Loose.xml', 'loose-draft')]
    index = {}
    for i, (name, identifier) in enumerate(paths):
        stamp = 1660000000 - i * 10000
        index[name] = dict(id=identifier, created=stamp, modified=stamp, order=i)
        if name.endswith('.xml'):
            path = root / name
            path.write_text(f'<title>{path.stem}</title>\n<img src=".assets/chart.png" width="500" height="800"/>\n')
            os.utime(path, (stamp, stamp))
    # Quiet upgrades this small FORMAT 4 fixture on open, retaining the IDs that seed its paper lines.
    (settings / 'format.json').write_text(json.dumps({'format': 4, 'id': '52ebcf93-55b1-47bc-82de-14b156d38afc'}))
    (settings / 'index.json').write_text(json.dumps(index))
    (settings / 'preferences.json').write_text(json.dumps(dict(appearance=look, theme='craft', english=True,
        language='en', seen_version='9.9.9', auto_update=False, quick_hotkey=False, telemetry=False)))
    (settings / 'settings.json').write_text(json.dumps({'sidebar_width': 240}))


def tile(shot, state):
    with Image.open(shot) as frame:
        if frame.size != (1872, 1300):
            raise ValueError(f'{shot.name} has size {frame.size}, expected a 936x650 window at 2x')
        # Devtools reports the folder's corners at (264,64) and (464,304).
        card = frame.crop((504, 104, 952, 648)).convert('RGB')
    result = Image.new('RGBA', TILE)
    # Sample the rear tab, the paper fan, the flaring side walls, the front's two
    # steps, the nameplate's unprinted area and the cast shadow under the folder.
    areas = [(-8,-8,207,10), (88,10,194,37), (-8,32,16,102), (180,32,208,102),
             (-11,105,16,186), (183,105,211,186), (44,111,156,146), (76,193,110,222),
             (22,232,178,258), (24,97,164,101)]
    if state == 'held':
        areas += [(75,40,159,129)]  # The carried sheet's seeded heading and body lines.
    elif state in ('rest', 'hover'):
        # Two strips through the test image measure its vertical position and which part
        # is still visible through the milky front. Their x positions avoid the title.
        areas += [(56,44,61,195), (142,44,147,195)]
    src, out = card.load(), result.load()
    for x0, y0, x1, y1 in areas:
        for y in range(y0 + 12, y1 + 12):
            for x in range(x0 + 12, x1 + 12):
                samples = (src[2*x,2*y], src[2*x+1,2*y], src[2*x,2*y+1], src[2*x+1,2*y+1])
                out[x,y] = tuple((sum(c)+2)//4 for c in zip(*samples)) + (255,)
    return result


def capture(quiet, binary, output):
    revision = subprocess.check_output(['git', '-C', quiet, 'rev-parse', 'HEAD'], text=True).strip()
    if revision != REVISION:
        raise ValueError(f'expected Quiet {REVISION}, got {revision}')
    atlas = Image.new('RGBA', (TILE[0] * len(STATES), TILE[1] * 2))
    with tempfile.TemporaryDirectory(prefix='quiet-folder-reference-') as tmp:
        for row, look in enumerate(('light', 'dark')):
            root = Path(tmp) / look
            seed, run = root / 'seed', root / 'run'
            library(seed, look)
            (root / 'home').mkdir()
            steps = root / 'steps.txt'
            steps.write_text(SCRIPT)
            env = dict(PATH=os.environ['PATH'], HOME=str(root/'home'), QUIET_MD_HOME=str(seed),
                       QUIET_MD_FOLDERS=str(root/'folders.json'), FDL_BIN=str(binary), FDL_NOBLINK='1', FDL_ANIMATE='1')
            cmd = [sys.executable, str(quiet/'tools/harness/run.py'), str(steps), str(seed), str(run)]
            proc = subprocess.run(cmd, env=env)
            log = (run / 'log').read_text(errors='replace') if (run / 'log').exists() else ''
            if proc.returncode or not (run/'lib/Project/Box/Loose.xml').is_file():
                raise RuntimeError(f'{look} capture or drop failed\n{log}')
            for message in ('frame 936 650 sidebar true 240', 'moveat "card:Box" at 264 64', 'moveat "card:Box" at 464 304'):
                if message not in log:
                    raise ValueError(f'Quiet geometry changed: {message!r} was absent from the log')
            for col, state in enumerate(STATES):
                part = tile(run/(state+'.png'), state)
                if state == 'arrival-00':
                    # The script driver waits 120 ms after mouse-up. Verify the first burst
                    # frame still shows an in-flight page, using the actual black chart edge.
                    x = next((x for x in range(24, 90) if max(part.getpixel((x+12,110))[:3]) < 16), None)
                    if x is None or not 34 <= x <= 64:
                        raise ValueError(f'arrival already settled or chart missing ({look}, x={x})')
                atlas.paste(part, (col*TILE[0], row*TILE[1]))
    atlas.save(output, optimize=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('quiet', type=Path)
    parser.add_argument('binary', type=Path)
    parser.add_argument('--output', type=Path, default=Path(__file__).with_name('materials.png'))
    args = parser.parse_args()
    capture(args.quiet.resolve(), args.binary.resolve(), args.output)
