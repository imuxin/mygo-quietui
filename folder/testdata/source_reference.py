"""Regenerate quiet-frames.csv.gz using the checked-out Quiet Rust sources.

python3 folder/testdata/source_reference.py ../quiet-md
The fixture contains all 121 frames of each trace. The Rust code below
supplies events and the 200 x 240 test desk. The spring integration, source
settings, paper geometry and front geometry are extracted from Quiet.
"""

from pathlib import Path
import gzip
import re
import subprocess
import sys
import tempfile

here = Path(__file__).resolve().parent
quiet = Path(sys.argv[1]) / "src"
card = (quiet / "folder_card.rs").read_text()
sidebar = (quiet / "sidebar_drag.rs").read_text()


def cut(text, start, end):
    i = text.index(start)
    return text[i:text.index(end, i)]


springs = cut(sidebar, "#[derive(Clone, Copy)]\npub(crate) struct Spring", "const SHOW:")
fx = cut(card, "struct FolderFx {", "pub(crate) struct CardDrag")
sheets = cut(card, "#[derive(Clone, Copy)]\nstruct Paper", "/// Everything both canvases")
poses = cut(card, "        fx.open.to =", "        let mut papers:")
arrival = cut(card, "            let t = pose_of(0,", "            if let Some(first)")
front = cut(card, "        let lean = 0.03", "        // ---- Elements:")
geometry = cut(card, "#[derive(Clone)]\nstruct Pose", "fn seed(")
mini = cut(card, "const MINI_W:", "#[derive(Default)]")

harness = r'''
use std::time::Instant;
const PAPERS: usize = 3;
SPRINGS
MOTION
SHEETS
GEOMETRY
MINI

fn point(a: [f32;2], b: [f32;2], frame:i32, first:i32, last:i32) -> [f32;2] {
    let t = ((frame-first) as f32 / (last-first) as f32).clamp(0.,1.);
    [a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t]
}

fn main() {
    let (w,h)=(200f32,240f32);
    let origin=[224.,0.,w,h];
    let from=[224.+0.31*w,0.67*h];
    let goal=[0.54*w,0.50*h];
    let outside=[224.+0.10*w,0.83*h];
    let grab=[(from[0]-224.)/w,from[1]/h];
    for name in ["hover","drop","return","reentry"] {
        let fx=&mut FolderFx::new();
        let mut at=from;
        let mut carried=None::<Spring<4>>;
        let (mut returning,mut inside,mut first)=(false,false,true);
        for n in 0..=120 {
            let dt=if n==0 {0.} else if n==1 {1./120.} else {1./60.};
            let hot = if name=="hover" {(8..56).contains(&n)} else {name!="return" && (53..76).contains(&n)};
            if name=="hover" && n==30 {fx.dip.v+=PRESS;}
            if name!="hover" && (9..=53).contains(&n) {
                at=if name=="reentry" && n>=39 {point(outside,goal,n,38,48)}
                   else if (name=="return" || name=="reentry") && n>=29 {point(goal,outside,n,28,37)}
                   else {point(from,goal,n,8,25)};
                let over=at[0]>=0. && at[0]<w && at[1]>=0. && at[1]<h;
                if over && !inside {fx.dip.v-=ENTER;}
                inside=over;
                if carried.is_none() {carried=Some(Spring::new(origin));}
                if n==53 {
                    if inside {
                        let s=carried.take().unwrap();
                        fx.arrival=Some(("doc".to_owned(),Spring::new(s.p)));
                        fx.dip.v+=DROP;
                    } else {
                        returning=true;
                        carried.as_mut().unwrap().target=origin;
                    }
                    inside=false;
                }
            }
            let over=inside;
            POSES
            let papers:Vec<Paper>=(0..3).map(|i| pose_of(i,fx.papers[i].p)).collect();
            if let Some((_,s))=&mut fx.arrival {
                ARRIVAL
                if still {fx.arrival=None;}
            }
            FRONT
            if let Some(s)=&mut carried {
                if !returning {
                    let (mut x,mut y)=(at[0]-grab[0]*MINI_W,at[1]-grab[1]*MINI_H);
                    if inside {x+=(w/2.-MINI_W/2.-x)*0.45; y+=(0.56*h-MINI_H-y)*0.45;}
                    s.target=[x,y,MINI_W,MINI_H];
                }
                let moving=s.step(if first {1./120.} else {dt});
                first=false;
                if returning && !moving {carried=None;}
            }
            print!("{name},{n}");
            for x in [o,m,dip,fx.open.v,fx.mouth.v,fx.dip.v,fx.papers[0].p,fx.papers[1].p,fx.papers[2].p,pose.lift,pose.yl,pose.yr,pose.inset] {print!(",{x}");}
            for p in pose.papers {for x in [p.cx,p.cy,p.w,p.h,p.rot] {print!(",{x}");}}
            let (kind,r)=if let Some(s)=&carried {(if returning {2} else {1},s.p)} else if let Some((_,s))=&fx.arrival {(3,s.p)} else {(0,[0.;4])};
            print!(",{kind}"); for x in r {print!(",{x}");} println!();
        }
    }
}
'''

for key, value in {
    'SPRINGS': springs, 'MOTION': fx, 'SHEETS': sheets, 'GEOMETRY': geometry,
    'MINI': mini, 'POSES': poses, 'ARRIVAL': arrival, 'FRONT': front,
    'PRESS': cut(card, 'f.dip.v += 2.', ';').split('+= ')[1],
    'ENTER': cut(card, 'f.dip.v -= ', ';').split('-= ')[1],
    'DROP': cut(card, 'fx.dip.v += ', ';').split('+= ')[1],
}.items():
    harness = re.sub(r'\b' + key + r'\b', lambda _: value, harness)

with tempfile.TemporaryDirectory() as tmp:
    src = Path(tmp) / 'reference.rs'
    exe = Path(tmp) / 'reference'
    src.write_text(harness)
    subprocess.run(['rustc', '--edition=2024', '-Awarnings', str(src), '-o', str(exe)], check=True)
    data = subprocess.check_output([str(exe)])
    assert len(data.splitlines()) == 4 * 121
    (here / 'quiet-frames.csv.gz').write_bytes(gzip.compress(data, compresslevel=9, mtime=0))
