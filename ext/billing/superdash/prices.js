// Each "Check prices" link asks the processors about one SKU: when the page opens, and again when it's clicked. The
// link's page has the answer in its data-prices, which goes in the data-prices beside the link. A data-quiet link is
// only for browsers without scripts, so it goes once this runs.
{
  const check = async (link) => {
    const here = link.parentElement.querySelector('[data-prices]')
    here.textContent = 'Checking…'
    try {
      const page = new DOMParser().parseFromString(await (await fetch(link.href)).text(), 'text/html')
      here.replaceChildren(...page.querySelector('[data-prices]').childNodes)
    } catch {
      here.textContent = "Couldn't check them."
    }
  }
  for (const link of document.querySelectorAll('[data-check]')) {
    link.addEventListener('click', (e) => { e.preventDefault(); check(link) })
    link.hidden = link.dataset.quiet !== undefined
    check(link)
  }
}
