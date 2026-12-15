// Shared runtime for design pages. A page defines draw(model, frameMs) which
// fills #card and returns a Promise; Go calls window.render(payload) and then
// screenshots the returned rectangle.

export const wn8Color = (r) => {
  const steps = [
    [301, '#ff0000'], [451, '#fb5353'], [651, '#ffa031'], [901, '#fff441'], [1201, '#95f53e'],
    [1601, '#67be33'], [2001, '#6aecff'], [2451, '#2eaec1'], [2901, '#d06cff'], [Infinity, '#a057c1'],
  ];
  if (!(r > 0)) return '#777';
  return steps.find(([max]) => r < max)[1];
};

export const wn8Name = (r) => {
  const names = [[301, 'Very Bad'], [451, 'Bad'], [651, 'Below Avg'], [901, 'Average'], [1201, 'Above Avg'],
    [1601, 'Good'], [2001, 'Very Good'], [2451, 'Great'], [2901, 'Unicum'], [Infinity, 'Super Unicum']];
  if (!(r > 0)) return '';
  return names.find(([max]) => r < max)[1];
};

const num = (s) => {
  const n = parseFloat(String(s).replace('%', ''));
  return Number.isFinite(n) ? n : null;
};

const blocksOf = (overview) => overview.blocks.flatMap((c) => c.blocks);
const pick = (blocks, tag) => {
  const b = blocks.find((x) => x.tag === tag);
  if (!b) return null;
  return { label: b.label, session: b.data.session, career: b.data.career, s: num(b.data.session), c: num(b.data.career) };
};

// model flattens session.Cards into what designs need.
export function model(p, hero = 0) {
  const u = p.cards.unrated, r = p.cards.rating;
  const ub = blocksOf(u.overview), rb = blocksOf(r.overview);
  const vehicle = (v) => {
    const b = v.blocks;
    return {
      name: v.title, tier: v.meta, kind: v.type,
      battles: pick(b, 'battles'), winrate: pick(b, 'winrate'), damage: pick(b, 'avg_damage'), wn8: pick(b, 'wn8'),
    };
  };
  return {
    nickname: p.nickname, clan: p.clanTag, realm: p.realm, frame: p.frame || hero,
    unrated: {
      title: u.overview.title,
      battles: pick(ub, 'battles'), winrate: pick(ub, 'winrate'), wn8: pick(ub, 'wn8'),
      tier: pick(ub, 'avg_tier'), damage: pick(ub, 'avg_damage'),
    },
    rating: {
      title: r.overview.title,
      battles: pick(rb, 'battles'), winrate: pick(rb, 'winrate'), rating: pick(rb, 'ranked_rating'),
      ratio: pick(rb, 'damage_ratio'), damage: pick(rb, 'avg_damage'),
    },
    vehicles: (u.vehicles || []).map(vehicle),
    highlights: (u.highlights || []).map((h) => ({ ...vehicle(h), label: h.meta })),
  };
}

// Deterministic per-player randomness, so the same player always gets the same look.
export function seeded(str) {
  let h = 2166136261;
  for (const c of str) h = Math.imul(h ^ c.charCodeAt(0), 16777619);
  return () => ((h = Math.imul(h ^ (h >>> 15), 2246822507) ^ Math.imul(h ^ (h >>> 13), 3266489909)) >>> 0) / 4294967296;
}

export const esc = (s) => String(s ?? '').replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);

// Pause every CSS/Web animation on the page at the same moment.
export function freeze(frameMs) {
  for (const a of document.getAnimations()) {
    a.pause();
    a.currentTime = frameMs;
  }
}

const fontsReady = (async () => {
  await document.fonts.ready;
})();

// hero: the animation time (ms) a still freezes at when the caller passes none.
export function install(draw, { hero = 1200 } = {}) {
  window.render = async (payload) => {
    const m = model(payload, hero);
    const err = await draw(m, m.frame);
    await fontsReady;
    freeze(m.frame);
    const el = document.getElementById('card');
    const r = el.getBoundingClientRect();
    return { X: Math.floor(r.x), Y: Math.floor(r.y), W: Math.ceil(r.width), H: Math.ceil(r.height), Err: err || '' };
  };
  const sample = new URLSearchParams(location.search).get('sample');
  const go = async () => {
    // Warm-up: preload every face/axis and run one draw so shaders compile before timing.
    await Promise.all([...document.fonts].map((f) => f.load().catch(() => {})));
    const p = await (await fetch('sample-' + (sample || 'full') + '.json')).json();
    if (sample) p.frame = +(new URLSearchParams(location.search).get('frame') || 1200);
    await window.render(p);
    window.ready = true;
  };
  go();
}

export const params = new URLSearchParams(location.search);
