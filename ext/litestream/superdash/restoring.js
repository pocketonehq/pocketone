// Asks every second whether the app is back and the restore is done, for three minutes.
{
  const home = '/_/litestream/'
  const wait = async () => {
    for (let i = 0; i < 180; i++) {
      await new Promise((r) => setTimeout(r, 1000))
      try {
        const res = await fetch(home)
        if (res.ok && !(await res.text()).includes('data-restoring')) return location.assign(home)
      } catch {} // still restarting
    }
  }
  wait()
}
