import asyncio
import json
import os
import urllib.request

import websockets


async def main() -> None:
    cdp_url = os.getenv("CDP_URL", "http://127.0.0.1:9222")

    version_url = f"{cdp_url.rstrip('/')}/json/version"
    with urllib.request.urlopen(version_url, timeout=5) as response:
        version = json.loads(response.read().decode())

    async with websockets.connect(version["webSocketDebuggerUrl"], open_timeout=5) as cdp:
        await cdp.send(json.dumps({"id": 1, "method": "Browser.getVersion"}))
        message = json.loads(await asyncio.wait_for(cdp.recv(), timeout=5))

    product = message["result"]["product"]
    print(f"Connected to {product}", flush=True)


if __name__ == "__main__":
    asyncio.run(main())
