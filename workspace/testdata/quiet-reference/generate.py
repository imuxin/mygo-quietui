"""Regenerate the motion tracks from the mygo-quietui module directory.

    python3 workspace/testdata/quiet-reference/generate.py ../quiet-md

The Rust harness supplies a synthetic tree, pointer and clock. Sidebar tracks
sample a 64 Hz display, including the pin's 1/120 s first step. The switch and
scrollbar sample every 10 ms. Toasts sample the deadlines and paused clocks.
The Go tests read the resulting CSVs without an upstream checkout or display.
"""

from pathlib import Path
import re
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
REVISION = 'b359a03896429bf090fc3e7f37ff188db800f3fa'


def between(text, start, end):
    left = text.index(start)
    return text[left:text.index(end, left)]


def expression(text, pattern):
    matches = re.findall(pattern, text)
    if len(matches) != 1:
        raise ValueError(f'expected one occurrence of {pattern!r}, found {len(matches)}')
    return matches[0]


def generate(quiet):
    revision = subprocess.check_output(['git', '-C', quiet, 'rev-parse', 'HEAD'], text=True).strip()
    if revision != REVISION:
        raise ValueError(f'expected Quiet {REVISION}, got {revision}')
    tree = (quiet / 'src/sidebar_drag.rs').read_text()
    pin = (quiet / 'src/pin_drag.rs').read_text()
    sidebar = (quiet / 'src/sidebar.rs').read_text()
    design = (quiet / 'src/design/mod.rs').read_text()
    control = (quiet / 'src/design/control.rs').read_text()
    scroll = (quiet / 'src/design/scroll.rs').read_text()
    toast = (quiet / 'src/design/toast.rs').read_text()
    theme = (quiet / 'src/theme.rs').read_text()
    closing = between(tree, 'if let Some(at) = d.anchor {', 'let fi = match &d.folder')
    ghost = expression(pin, r'\.left\(px\((x [^)]*)\)\)\.top\(px\((y [^)]*)\)\)\.w\(px\((width [^)]*)\)\)')
    # GPUI's entities and paints are outside this harness. Keep the expressions
    # used immediately before paint, including the clamp, offsets and direction.
    parts = {
        'SPRINGS': between(tree, '#[derive(Clone, Copy)]\npub(crate) struct Spring', '/// A row that just left'),
        'DRAWER_AND_PILL': between(tree, 'struct Drawer {', 'pub(crate) struct Drag {'),
        'HOVER_TARGET': between(tree, 'let hot = hovered == ', '                let spring ='),
        'PILL_STEP': between(tree, 'match (picked, &mut fd.pill)', '        if let Some(d) = fd.active'),
        'ROW_H': expression(sidebar, r'const ROW_H: f32 = ([^;]+);'),
        'GAP': expression(design, r'sidebar_gap: ([\d.]+),'),
        'REVEAL': between(closing, 'let local = ', '\n                    closing.push'),
        'REVEAL_ALPHA': expression(closing, r', edge, (local [^;]+?)\)\);'),
        'FACE_Y': expression(tree, r'clipped\(el, \*x, (\*y [^,]+), \*w, Some\(\*band\)\)'),
        'PIN_SLOT': between(pin, 'fn slot(', 'impl Workspace'),
        'PIN_LIFT': expression(pin, r'lift: (Fade::new\([^\)]+\)) }'),
        'PIN_REST_DT': expression(pin, r'last_frame.replace\(now\).map_or\(([^,]+),'),
        'PIN_GHOST': '(' + ', '.join(ghost) + ')',
        'PIN_LANDING': expression(pin, r'let mut s = Spring::new\(\[(.+?)\]\);').replace('f32::from(d.at.y - d.offset.y)', 'pointer_top'),
        'HOVER_ALPHA': expression(theme, r'fn sidebar_hover\(\).*?N1000, ([\d.]+)'),
        'PICK_ALPHA': expression(theme, r'fn sidebar_selected\(\).*?N1000, ([\d.]+)'),
        'SLIDE': between(control, 'const SLIDE:', '\n\nfn mix('),
        'SWITCH_TIME': between(control, 'let k = at.map_or', '\n                if k'),
        'SWITCH_PROGRESS': between(control, 'let e = 1. - (1. - k)', '\n            }'),
        'TRAVEL': expression(control, r'let travel = (.*?);').replace('g.switch_w', expression(design, r'switch_w: ([\d.]+),')).replace('g.thumb', expression(design, r'thumb: ([\d.]+),')),
        'TOAST_TIMES': between(toast, 'const LIFE:', '/// Below the window'),
        'TOAST_CLOCK': between(toast, 'struct Clock {', 'struct Live {'),
        'SCROLL_TIMES': between(scroll, 'pub const HIDE:', '/// How far the thumb keeps'),
        'SCROLL_CLOCK': between(scroll, '#[derive(Default)]\npub struct Fade {', '/// A thumb a box lays out'),
    }
    template = (HERE / 'traces.rs').read_text()
    rust = re.sub(r'/\* ([A-Z_]+) \*/', lambda m: parts.pop(m[1]), template)
    if parts:
        raise ValueError(f'unused source fragments: {list(parts)}')
    ui = HERE.parents[2] / 'ui/testdata/quiet-reference'
    ui.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='quiet-motion-rust-') as tmp:
        source, program = Path(tmp) / 'traces.rs', Path(tmp) / 'traces'
        source.write_text(rust)
        subprocess.run(['rustc', '--edition=2024', '-Awarnings', str(source), '-o', str(program)], cwd=quiet, check=True)
        for track in ('hover', 'selection', 'drawer', 'pins', 'switch', 'toast', 'scroll'):
            csv = subprocess.check_output([program, track])
            target = ui if track in ('switch', 'toast', 'scroll') else HERE
            (target / (track + '.csv')).write_bytes(csv)
            print(f'{track}: {len(csv.splitlines()) - 1} frames')


if __name__ == '__main__':
    generate(Path(sys.argv[1]).resolve())
