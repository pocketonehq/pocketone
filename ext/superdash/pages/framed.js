// A page open in a panel (panel.js) has only its own content. This runs before anything is drawn.
if (window !== parent) document.documentElement.dataset.framed = frameElement?.closest('.small') ? 'small' : ''
