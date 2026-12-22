"""Kotek ma przeżyć wyjęcie pendrive'a.    python3 nosnik.py Deus.exe        (wywołuje to zbuduj.sh)

Windows doczytuje program z dysku w trakcie pracy, więc po wyjęciu pendrive'a kotek mógłby się w dowolnej
chwili wysypać. Dwie flagi w nagłówku każą najpierw wczytać całość, gdy plik leży na nośniku wymiennym
albo w sieci (IMAGE_FILE_REMOVABLE_RUN_FROM_SWAP i IMAGE_FILE_NET_RUN_FROM_SWAP).
"""
import struct
import sys

with open(sys.argv[1], 'r+b') as f:
    f.seek(0x3c)
    pe = struct.unpack('<I', f.read(4))[0]
    f.seek(pe)
    assert f.read(4) == b'PE\0\0', 'to nie jest program na Windowsa'
    f.seek(pe + 22)
    flags = struct.unpack('<H', f.read(2))[0] | 0x0400 | 0x0800
    f.seek(pe + 22)
    f.write(struct.pack('<H', flags))
