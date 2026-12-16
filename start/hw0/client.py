import socket
import sys


EXPECTED_RESPONSE = b"OK\n"


def main():
    try:
        with socket.create_connection(("localhost", 8080), timeout=5) as connection:
            with connection.makefile("rb") as response:
                # Читаем до закрытия соединения или до первого лишнего байта.
                received = response.read(len(EXPECTED_RESPONSE) + 1)
    except OSError as error:
        print(f"Ошибка соединения: {error}", file=sys.stderr)
        return 1

    if received != EXPECTED_RESPONSE:
        print(f"Ожидался ответ {EXPECTED_RESPONSE!r}, получено {received!r}", file=sys.stderr)
        return 1

    print(received.decode("ascii"), end="")
    return 0


if __name__ == "__main__":
    sys.exit(main())
