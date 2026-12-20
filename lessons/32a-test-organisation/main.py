import os
import shutil
import tempfile
import unittest


def load_config(path):
    cfg = {}
    with open(path) as f:
        for line in f:
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            k, sep, v = line.partition("=")
            if not sep:
                raise ValueError(f"{path}: no = in {line!r}")
            cfg[k.strip()] = v.strip()
    return cfg


class LoadConfigTest(unittest.TestCase):
    def write_config(self, text):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)  # like t.Cleanup: runs after the test, last first
        path = os.path.join(d, "app.conf")
        with open(path, "w") as f:
            f.write(text)
        return path

    def test_load_config(self):
        path = self.write_config("# shop settings\nport = 8080\nname = shop\n")
        self.assertEqual(load_config(path), {"port": "8080", "name": "shop"})

    def test_missing(self):
        with self.assertRaises(FileNotFoundError):
            load_config(os.path.join(tempfile.gettempdir(), "no-such-dir", "missing.conf"))


if __name__ == "__main__":
    unittest.main(verbosity=2)
