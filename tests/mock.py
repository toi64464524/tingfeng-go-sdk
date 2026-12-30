"""仅在本机回环地址运行，生成临时凭证并逐字节核对五种客户端的请求。"""
import hashlib
import hmac
import json
import os
import secrets
import subprocess
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


def hash_body(body):
    return hashlib.sha256(body).hexdigest()


def sign(secret, text):
    return hmac.new(secret.encode(), text.encode(), hashlib.sha256).hexdigest()


address = "0x" + "1"*40
create = {"address": address, "custom_reference": "客户-42"}
create.update(event_codes=["ethereum.usdt.income"],
              min_income_usd="0.10", min_expense_usd="2.50", transaction_types=["normal"])
update = {"rule_mode":"inherit","expires_at":"2030-01-01T00:00:00.000Z","min_income_usd":"0.25", "min_expense_usd":"2.50","rule_version": "1", "own_state": "paused"}
delete = {"rule_version": "2"}
steps = [
    ("GET", "app", None, 200, {"app":{"id":"app_demo","chain":"ethereum"}}),
    ("GET", "events", None, 200, {"implemented_enabled_event_codes":["ethereum.usdt.income"]}),
    ("GET", "addresses?limit=25", None, 200, {"items":[], "next_after_id":"monitor_A"}),
    ("GET", "addresses?limit=25&after_id=monitor_A", None, 200, {"items":[], "next_after_id":None}),
    ("POST", "addresses/batch", {'action': 'create', 'items': [{'address': '0x1111111111111111111111111111111111111111'}, {'address': '0x2222222222222222222222222222222222222222', 'min_income_usd': '5', 'min_expense_usd': '2.50'}]}, 200,
     {'succeeded': 2, 'failed': 0, 'results': [{'index': 0, 'status': 201, 'monitor': {'id': 'monitor_A', 'rule_version': '1'}}, {'index': 1, 'status': 201, 'monitor': {'id': 'monitor_B', 'rule_version': '1'}}]}),
    ("POST", "addresses/batch", {'action': 'update', 'items': [{'id': 'monitor_A', 'own_state': 'paused'}, {'id': 'monitor_B', 'own_state': 'active', 'min_income_usd': '1', 'min_expense_usd': '2.50'}]}, 200,
     {'succeeded': 2, 'failed': 0, 'results': [{'index': 0, 'status': 200, 'monitor': {'id': 'monitor_A', 'own_state': 'paused', 'rule_version': '2'}}, {'index': 1, 'status': 200, 'monitor': {'id': 'monitor_B', 'own_state': 'active', 'rule_version': '3'}}]}),
    ("POST", "addresses/batch", {'action': 'delete', 'items': [{'id': 'monitor_A'}, {'id': 'monitor_B'}]}, 200,
     {'succeeded': 1, 'failed': 1, 'results': [{'index': 0, 'status': 200, 'monitor': {'id': 'monitor_A', 'deleted': True, 'rule_version': '2'}}, {'index': 1, 'status': 404, 'message': '监控地址不存在'}]}),
    ("POST", "addresses/batch", {'action': 'query', 'items': [{'id': 'monitor_A'}, {'id': 'monitor_B'}]}, 200,
     {'succeeded': 2, 'failed': 0, 'results': [{'index': 0, 'status': 200, 'monitor': {'id': 'monitor_A', 'display_address': '0x1111111111111111111111111111111111111111', 'own_state': 'active', 'rule_version': '1'}}, {'index': 1, 'status': 200, 'monitor': {'id': 'monitor_B', 'display_address': '0x2222222222222222222222222222222222222222', 'own_state': 'paused', 'rule_version': '2'}}]}),
    ("POST", "addresses/batch", {"action":"query","items":[{"id":"monitor_A"},{"id":"monitor_B"}]}, 200,
     {"succeeded":1,"failed":1,"results":[{"index":0,"status":200,"monitor":{"id":"monitor_A"}},{"index":1,"status":404,"message":"监控地址不存在"}]}),
    ("POST", "addresses", {"address":address}, 201, {"monitor":{"id":"monitor_X","rule_version":"1"}}),
    ("PATCH", "addresses/monitor_X", {"expires_at":1893456000,"min_income_usd":"1", "min_expense_usd":"2.50","transaction_types":["normal"]}, 200, {"monitor":{"rule_version":"4"}}),
    ("DELETE", "addresses/monitor_X", None, 200, {"monitor":{"deleted":True}}),
    ("POST", "addresses", create, 201, {"monitor":{"id":"monitor_B","rule_version":"1"}}),
    ("GET", "addresses/monitor_B", None, 200, {"monitor":{"id":"monitor_B","rule_version":"1"}}),
    ("PATCH", "addresses/monitor_B", update, 200, {"monitor":{"id":"monitor_B","rule_version":"2"}}),
    ("DELETE", "addresses/monitor_B", delete, 200, {"monitor":{"id":"monitor_B","deleted":True}}),
    ("GET", "addresses/missing", None, 404, {"message":"监控地址不存在"}),
]
nonces = set()
api = secrets.token_hex(32)


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def handle_request(self):
        method, path, expected, code, response = steps[0]
        body = self.rfile.read(int(self.headers.get("Content-Length", "0")))
        ts, nonce = self.headers["X-Tingfeng-Timestamp"], self.headers["X-Tingfeng-Nonce"]
        assert self.command == method and self.path == "/api/v1/" + path
        assert self.headers["X-Tingfeng-Key-Id"] == "api_demo" and abs(int(ts)-time.time()) < 30
        assert 16 <= len(nonce) <= 128 and nonce not in nonces
        nonces.add(nonce)
        assert (body == b"" if expected is None else json.loads(body) == expected and
                self.headers.get_content_type() == "application/json")
        text = "\n".join(("TINGFENG-API-V1","api_demo",ts,nonce,method,self.path,hash_body(body)))
        assert hmac.compare_digest(sign(api, text), self.headers["X-Tingfeng-Signature"])
        steps.pop(0)
        raw = json.dumps({"data":response} if code < 300 else response).encode()
        self.send_response(code)
        self.send_header("Content-Type","application/json")
        self.send_header("Content-Length",str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    do_GET = do_POST = do_PATCH = do_DELETE = handle_request


if __name__ == "__main__":
    if len(sys.argv) < 2 or not __debug__:
        raise SystemExit("请按 README 传入测试命令，勿使用 -O")
    with ThreadingHTTPServer(("127.0.0.1",0), Handler) as server:
        threading.Thread(target=server.serve_forever,daemon=True).start()
        secret = secrets.token_hex(32)
        body = '{"request_id":"batch1","app_id":"app_demo","notifications":[{"notification_id":"n1","event":{"amount_usd":"0.123456789123456789"},"transaction_type":"normal"},{"notification_id":"n2","event":{"amount_usd":null},"transaction_type":"internal"}]}'
        # 将手册的双向激活通知放入同一批次，验证签名和逐条解析。
        from pathlib import Path
        sample = (Path(__file__).resolve().parents[1] / "webhooks/tron.md").read_text(encoding="utf8")
        pair = json.loads(sample.split("## tron-account-activate", 1)[1].split("```json", 1)[1].split("```", 1)[0])
        payload = json.loads(body)
        payload["notifications"].extend(pair["notifications"])
        section = sample.split("## tron-staking-withdraw", 1)[1].split("## tron-trx-income", 1)[0]
        for chunk in section.split("```json")[1:]:
            payload["notifications"].extend(json.loads(chunk.split("```", 1)[0])["notifications"])
        # 从手册读取双方的授权与撤销回调，一起验签。
        for suffix in ("approval", "approval_received"):
            section = sample.split("## tron-usdt-" + suffix + "\n", 1)[1].split("\n## ", 1)[0]
            for chunk in section.split("```json")[1:]:
                payload["notifications"].extend(json.loads(chunk.split("```", 1)[0])["notifications"])
        assert len(payload["notifications"]) == 10, "授权示例数量不符"
        body = json.dumps(payload, separators=(",", ":"))
        ts, nonce = str(int(time.time())), secrets.token_hex(16)
        sig = sign(secret, "\n".join(("v1",ts,nonce,hash_body(body.encode()))))
        headers = {"X-Tingfeng-Key-Id":"hook_demo","X-Tingfeng-Request-Id":"batch1",
                   "X-Tingfeng-Timestamp":ts,"X-Tingfeng-Nonce":nonce,"X-Tingfeng-Signature":"v1="+sig}
        env = dict(os.environ, TF_BASE_URL="http://127.0.0.1:"+str(server.server_port),
                   TF_API_KEY_ID="api_demo", TF_API_SECRET=api, TF_WEBHOOK_KEY_ID="hook_demo",
                   TF_WEBHOOK_SECRET=secret, TF_TEST_BODY=body, TF_TEST_HEADERS=json.dumps(headers))
        subprocess.run(sys.argv[1:], env=env, check=True, timeout=150)
        server.shutdown()
        assert not steps
        print("PASS: 17 signed requests, valid webhook and tampered body")
