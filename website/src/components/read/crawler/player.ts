// Runs a looping figure: it plays while it's on screen, has a Pause button, and with reduced
// motion on it shows its last frame and stands still. A figure is a function of the clock.
export function play(root: HTMLElement, end: number, draw: (t: number) => void) {
  const stage = root.querySelector<HTMLElement>('.stage')!
  const button = root.querySelector('button')!
  const still = matchMedia('(prefers-reduced-motion: reduce)')
  let t = 0, last = 0, frame = 0, seen = false, paused = false
  const tick = (now: number) => {
    t = (t + Math.min(0.1, (now - last) / 1000)) % end
    last = now
    draw(t)
    frame = requestAnimationFrame(tick)
  }
  function update() {
    cancelAnimationFrame(frame)
    button.hidden = still.matches
    button.textContent = paused ? 'Play' : 'Pause'
    if (still.matches) return draw(end - 0.001)
    draw(t)
    if (seen && !paused) frame = requestAnimationFrame(now => { last = now; tick(now) })
  }
  new IntersectionObserver(([e]) => { seen = e.isIntersecting; update() }, { threshold: 0.35 }).observe(stage)
  still.addEventListener('change', update)
  button.addEventListener('click', () => { paused = !paused; update() })
  update()
}
