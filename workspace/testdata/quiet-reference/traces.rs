// Input sequences for generate.py. The named comments insert source from Quiet.
use std::cell::Cell;
use std::time::Duration;

#[derive(Clone, Copy)]
struct Instant(Duration);
thread_local! { static TIME: Cell<Duration> = const { Cell::new(Duration::ZERO) }; }
impl Instant {
    fn now() -> Self { Self(TIME.get()) }
    fn elapsed(self) -> Duration { Self::now().duration_since(self) }
    fn duration_since(self, other: Self) -> Duration { self.0 - other.0 }
}

const TICK: f32 = 1. / 64.;
const ROW_H: f32 = /* ROW_H */;
const PITCH: f32 = ROW_H + /* GAP */;
struct Row;
/* SPRINGS */
/* DRAWER_AND_PILL */
/* PIN_SLOT */

fn hover() {
    let mut rows = [RowFx::new(); 2];
    let mut hovered = None;
    println!("frame,event,alpha,alpha_v,beta,beta_v,alpha_wash,beta_wash");
    for frame in 0..=72 {
        let event = match frame { 1 | 25 => "Alpha", 11 => "Beta", 18 | 34 => "leave", _ => "" };
        if !event.is_empty() { hovered = (event != "leave").then_some(event); }
        for (fx, id) in rows.iter_mut().zip(["Alpha".to_owned(), "Beta".to_owned()]) {
            let high = true;
            /* HOVER_TARGET */
            fx.step(if frame == 0 { 0. } else { TICK });
        }
        let [a, b] = rows.map(|r| r.hover);
        let wash = |f: Fade| if f.unit() > 0.005 { f.unit() * /* HOVER_ALPHA */ } else { 0. };
        println!("{frame},{event},{},{},{},{},{},{}", a.p, a.v, b.p, b.v, wash(a), wash(b));
    }
}

fn selection() {
    struct State { pill: Option<Pill> }
    let fd = &mut State { pill: None };
    let mut pick = "Alpha";
    println!("frame,event,y,vy,travel,alpha");
    for frame in 0..=80 {
        let event = match frame { 1 | 23 => "Cedar", 7 => "Beta", _ => "" };
        if !event.is_empty() { pick = event; }
        let index = match pick { "Alpha" => 1, "Beta" => 2, _ => 3 };
        let picked = Some((pick.to_string(), [0., index as f32 * PITCH, 200.]));
        let (high, mut moving, dt) = (true, false, if frame == 0 { 0. } else { TICK });
        /* PILL_STEP */
        let p = fd.pill.as_ref().unwrap();
        println!("{frame},{event},{},{},{},{}", p.pos.p[1], p.pos.v[1], p.travel as u8, /* PICK_ALPHA */);
    }
}

fn drawer() {
    // Folder 0, four children, a sibling. Either direction may reverse twice.
    let full = 4. * PITCH;
    let mut d = Drawer::new(None, vec![], false, None, 0.);
    d.done = true;
    println!("frame,event,open,moving,h,from,duration,below,alpha0,face0,alpha1,face1,alpha2,face2,alpha3,face3");
    for frame in 0..=45 {
        let event = match frame { 1 | 8 => "open", 5 | 23 => "close", _ => "" };
        if !event.is_empty() { d = Drawer::new(None, vec![], event == "open", None, d.h); }
        if !d.done { d.step(TICK, full, full); }
        print!("{frame},{event},{},{},{},{},{},{}", d.opening as u8, !d.done as u8, d.h, d.from, d.dur.unwrap_or(0.), PITCH + d.h);
        for n in 0..4 {
            /* REVEAL */
            let a = /* REVEAL_ALPHA */;
            let y = &(PITCH + n as f32 * PITCH);
            let face = /* FACE_Y */;
            print!(",{a},{face}");
        }
        println!();
    }
}

fn pins() {
    // Drag the first pin beyond C, back toward B and out beyond C again.
    let mids = [0., PITCH, 2.*PITCH].map(|top| top + ROW_H / 2.);
    let mut springs = [Spring::new([0.]); 3];
    let mut lift = /* PIN_LIFT */;
    let mut held = false;
    let mut pointer_top = 0.;
    let mut to = 0;
    println!("frame,event,slot,lift,lift_v,ghost_x,ghost_y,ghost_w,a_y,a_v,b_y,b_v,c_y,c_v");
    for frame in 0..=61 {
        let event = match frame { 1 | 14 => "past-c", 7 => "past-b", 21 => "drop", _ => "" };
        match event {
            "past-c" | "past-b" => {
                pointer_top = if event == "past-c" { 2.*PITCH + 8. } else { PITCH + 4. };
                to = slot(&mids, 0, pointer_top + ROW_H / 2.);
                held = true; lift.to = 1.;
            }
            "drop" => {
                held = false;
                springs = [Spring::new([0.]); 3];
                let top = 0.;
                springs[0] = Spring::from_to([/* PIN_LANDING */], [0.]);
            }
            _ => {}
        }
        let dt = if frame == 0 { 0. } else if frame == 1 { /* PIN_REST_DT */ } else { TICK };
        if held { lift.step(dt); }
        let l = if held { lift.p.max(0.) } else { 0. };
        let (x, y, width) = (0., pointer_top, 200.);
        let (gx, gy, gw) = /* PIN_GHOST */;
        let mut y = [0.; 3];
        for (i, s) in springs.iter_mut().enumerate() {
            s.target = [if held { aside(i, 0, to) } else { 0. }];
            s.step(dt);
            let index = if frame < 21 { i } else if i == 0 { to } else { i - 1 };
            y[i] = index as f32 * PITCH + s.p[0];
        }
        print!("{frame},{event},{to},{l},{},{gx},{gy},{gw}", if held { lift.v } else { 0. });
        for i in 0..3 { print!(",{},{}", y[i], springs[i].v[0]); }
        println!();
    }
}

/* SLIDE */
fn switch() {
    let (mut on, mut at) = (false, None::<Instant>);
    println!("ms,event,on,t,margin");
    for ms in (0..=500).step_by(10) {
        TIME.set(Duration::from_millis(ms));
        let flip = matches!(ms, 10 | 70 | 110 | 320);
        if flip { on = !on; at = Some(Instant::now()); }
        let t = {
            /* SWITCH_TIME */
            /* SWITCH_PROGRESS */
        };
        println!("{ms},{},{},{t},{}", if flip { "flip" } else { "" }, on as u8, (/* TRAVEL */) * t);
    }
}

/* TOAST_TIMES */
/* TOAST_CLOCK */
fn toast() {
    println!("case,ms,event,present,opacity");
    for case in ["plain", "action", "pause", "dismiss"] {
        TIME.set(Duration::ZERO);
        let life = if case == "action" { LIFE_ACTION } else { LIFE };
        let mut clock = Clock { life, ran: Duration::ZERO, since: Some(Instant::now()), closing: false };
        let start = (life * 1000.) as u64 - 300;
        let mut events = match case {
            "pause" => vec![(0,"show"),(3790,""),(3800,"enter"),(5000,""),(6990,""),(7000,"leave"),(7050,""),(7100,""),(7150,""),(7199,""),(7200,"")],
            "dismiss" => vec![(0,"show"),(800,"enter"),(6000,""),(7000,"dismiss"),(7025,""),(7075,""),(7125,""),(7175,"leave"),(7225,""),(7275,""),(7299,""),(7300,"")],
            _ => { let mut v = vec![(0,"show"),(start-1,"")]; v.extend((0..=300).step_by(25).map(|n| (start+n,""))); v.push((start+299,"")); v },
        };
        events.sort_by_key(|p| p.0);
        for (ms, event) in events {
            TIME.set(Duration::from_millis(ms));
            match event { "enter" => clock.stop(), "leave" if !clock.closing => clock.go(), "dismiss" => clock.close(), _ => {} }
            println!("{case},{ms},{event},{},{}", !clock.over() as u8, clock.opacity());
        }
    }
}

mod scrollbar {
    use super::*;
    /* SCROLL_TIMES */
    struct Window;
    struct App;
    fn wake(_: &mut Window, _: &mut App, _: Duration) {}
    /* SCROLL_CLOCK */
    pub fn track() {
        println!("ms,event,opacity");
        let fade = Fade::default();
        let mut active = false;
        for ms in (0..=1020).step_by(10) {
            TIME.set(Duration::from_millis(ms));
            let event = match ms { 0 => "enter", 240 => "leave", _ => "" };
            let mut a = fade.step(active, 0., &mut Window, &mut App);
            if !event.is_empty() {
                active = event == "enter";
                a = fade.step(active, 0., &mut Window, &mut App);
            }
            println!("{ms},{event},{a}");
        }
    }
}

fn main() {
    match std::env::args().nth(1).unwrap().as_str() {
        "hover" => hover(), "selection" => selection(), "drawer" => drawer(), "pins" => pins(),
        "switch" => switch(), "toast" => toast(), "scroll" => scrollbar::track(), _ => unreachable!(),
    }
}
