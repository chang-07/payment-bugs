"""proxy.py PORT LOG: a CONNECT proxy that reaches only Google's model and sign-in services. It logs and refuses the rest."""
import re
import socket
import sys
import threading
import time

ALLOWED = re.compile(
    r"^((daily-|autopush-)?cloudcode-pa(\.[a-z]+)?\.googleapis\.com"
    r"|(www|oauth2|play|antigravity[a-z-]*|people|content-[a-z]+|cloudaicompanion|firebase[a-z-]*|generativelanguage|aiplatform)\.googleapis\.com"
    r"|accounts\.google\.com"
    r"|[a-z0-9.-]*antigravity[a-z0-9.-]*\.(google|googleapis\.com|run\.app|goog))$")


def pipe(source, target):
    try:
        while data := source.recv(65536):
            target.sendall(data)
    except OSError:
        pass
    for side in (source, target):
        try:
            side.shutdown(socket.SHUT_RDWR)
        except OSError:
            pass


def handle(client):
    try:
        request = b""
        while b"\r\n\r\n" not in request and len(request) < 65536:
            data = client.recv(4096)
            if not data:
                return
            request += data
        match = re.match(rb"CONNECT ([^: ]+):(\d+) ", request)
        host = match[1].decode() if match else repr(request[:80])
        allowed = bool(match) and match[2] == b"443" and bool(ALLOWED.match(host))
        with open(sys.argv[2], "a") as log:
            log.write(f"{time.strftime('%H:%M:%S')} {'ok' if allowed else 'REFUSED'} {host}\n")
        if not allowed:
            client.sendall(b"HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\n\r\n")
            client.close()
            return
        server = socket.create_connection((host, 443), 30)
        server.settimeout(None)
        client.sendall(b"HTTP/1.1 200 OK\r\n\r\n")
        threading.Thread(target=pipe, args=(server, client), daemon=True).start()
        pipe(client, server)
    except OSError:
        client.close()


if __name__ == "__main__":
    listener = socket.socket()
    listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    listener.bind(("127.0.0.1", int(sys.argv[1])))
    listener.listen(64)
    while True:
        threading.Thread(target=handle, args=(listener.accept()[0],), daemon=True).start()
