import socket, time
s = socket.create_server(("127.0.0.1", 9200), backlog=128)
held = []
while True:
    held.append(s.accept()[0])
