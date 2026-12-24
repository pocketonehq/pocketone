const { data } = await new Promise((r) => (self.onmessage = r))
postMessage("first got " + data)
