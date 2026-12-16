import socket


def main():
    with socket.create_server(("127.0.0.1", 8080)) as server:
        while True:
            try:
                connection, _ = server.accept()
                with connection:
                    connection.sendall(b"OK\n")
            except ConnectionError:
                # Один оборванный сеанс не должен останавливать сервер.
                continue


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        pass
