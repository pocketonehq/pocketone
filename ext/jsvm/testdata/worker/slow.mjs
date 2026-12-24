await new Promise((r) => setTimeout(r, 20))
addEventListener("message", (e) => postMessage("slow got " + e.data))
