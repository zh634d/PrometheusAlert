#!/usr/bin/env python3
"""Mock webhook server for Yunzhijia and Lanxin testing.

Runs two HTTP servers on separate ports:
  - 9099 -> Yunzhijia (云之家) webhook
  - 9098 -> Lanxin   (蓝信)   webhook
"""
import json
import time
import threading
from http.server import HTTPServer, BaseHTTPRequestHandler


def make_handler(channel: str):
    """Build a handler bound to a specific channel."""

    class _Handler(BaseHTTPRequestHandler):
        def _ok(self, payload: dict):
            data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def do_POST(self):
            content_length = int(self.headers.get("Content-Length", 0))
            body = self.rfile.read(content_length).decode("utf-8") if content_length else ""
            ts = int(time.time())

            if channel == "yzj":
                resp = {"success": True, "code": 0, "msg": "success", "data": {"id": f"mock_yzj_{ts}"}}
            elif channel == "lx":
                resp = {"retCode": "0", "retMsg": "success", "data": f"mock_lx_{ts}"}
            else:
                resp = {"error": "unknown channel"}

            print(f"[mock-{channel}] POST {self.path} -> 200 {json.dumps(resp, ensure_ascii=False)}")
            print(f"  payload: {body[:300]}")
            self._ok(resp)

        def do_GET(self):
            print(f"[mock-{channel}] GET {self.path} -> 200")
            self._ok({"status": f"mock-{channel} running", "path": self.path})

        def log_message(self, fmt, *args):
            pass

    return _Handler


def run_server(port: int, channel: str):
    handler = make_handler(channel)
    server = HTTPServer(("0.0.0.0", port), handler)
    print(f"[mock] {channel} server listening on :{port}")
    server.serve_forever()


if __name__ == "__main__":
    yzj_port = 9099
    lx_port = 9098

    print(f"[mock] Starting mock webhook servers: yzj={yzj_port}, lx={lx_port}")

    t_yzj = threading.Thread(target=run_server, args=(yzj_port, "yzj"), daemon=True)
    t_lx = threading.Thread(target=run_server, args=(lx_port, "lx"), daemon=True)
    t_yzj.start()
    t_lx.start()

    try:
        # 主线程保活
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\n[mock] Shutting down")
