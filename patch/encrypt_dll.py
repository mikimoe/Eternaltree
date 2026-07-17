"""Encrypt a patched DLL back to the game's encrypted format (AES-CBC then XOR)."""
import os
import sys
import shutil
from Crypto.Cipher import AES

XOR_KEY = b"sSh0WZ1UakiaHTObbr1aebmYJcJZnc6w"[:32]
AES_KEY = b"SlVSbJGPv4FryAq9ODRmNFcbRKzQPUNy"[:32]
AES_IV  = b"Y2qI1JeNO8bXkVfSp"[:16]

PATCHED = r"d:\Steam\steamapps\common\悠久之树\private_server_analysis\patcher\out\7FDAB1E8CC76EAEE3A45AFDC0328CEEB_decrypted.dll"
TARGET  = r"d:\Steam\steamapps\common\悠久之树\eternaltree_Data\StreamingAssets\Base\bundles\7FDAB1E8CC76EAEE3A45AFDC0328CEEB"
BACKUP  = TARGET + ".bak"


def pkcs7_pad(data, block_size=16):
    pad_len = block_size - len(data) % block_size
    return data + bytes([pad_len] * pad_len)


def aes_encrypt(data):
    padded = pkcs7_pad(data)
    cipher = AES.new(AES_KEY, AES.MODE_CBC, AES_IV)
    return cipher.encrypt(padded)


def xor_data(data):
    return bytes(data[i] ^ XOR_KEY[i % len(XOR_KEY)] for i in range(len(data)))


def aes_decrypt(data):
    cipher = AES.new(AES_KEY, AES.MODE_CBC, AES_IV)
    decrypted = cipher.decrypt(data)
    pad_len = decrypted[-1]
    if 1 <= pad_len <= 16 and all(b == pad_len for b in decrypted[-pad_len:]):
        return decrypted[:-pad_len]
    return decrypted


def verify_roundtrip(original_patched):
    with open(original_patched, "rb") as f:
        patched_bytes = f.read()
    encrypted = xor_data(aes_encrypt(patched_bytes))
    xored = xor_data(encrypted)
    decrypted = aes_decrypt(xored)
    return decrypted == patched_bytes


def main():
    if not os.path.exists(PATCHED):
        print(f"ERROR: patched DLL not found: {PATCHED}")
        sys.exit(1)

    print("Verifying roundtrip (encrypt -> decrypt)...")
    if not verify_roundtrip(PATCHED):
        print("ERROR: roundtrip verification failed!")
        sys.exit(1)
    print("  OK - roundtrip verified")

    with open(PATCHED, "rb") as f:
        patched_bytes = f.read()
    print(f"Patched DLL size: {len(patched_bytes)} bytes")

    encrypted = xor_data(aes_encrypt(patched_bytes))
    print(f"Encrypted size: {len(encrypted)} bytes")

    if os.path.exists(TARGET):
        if not os.path.exists(BACKUP):
            shutil.copy2(TARGET, BACKUP)
            print(f"Backed up original to: {BACKUP}")
        else:
            print(f"Backup already exists: {BACKUP}")

    with open(TARGET, "wb") as f:
        f.write(encrypted)
    print(f"Wrote encrypted DLL to: {TARGET}")
    print("Done. To revert: copy .bak file back.")


if __name__ == "__main__":
    main()
