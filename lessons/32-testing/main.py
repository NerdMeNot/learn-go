import re
import unittest


def slug(title):
    return "-".join(re.findall(r"[^\W_]+", title.lower()))


class SlugTest(unittest.TestCase):
    def test_slug(self):
        cases = [
            ("simple", "Hello, World!", "hello-world"),
            ("extra spaces", "  Go   testing  ", "go-testing"),
            ("accents", "Café Crème", "café-crème"),
            ("empty", "", ""),
        ]
        for name, given, want in cases:
            with self.subTest(name):
                self.assertEqual(slug(given), want)


if __name__ == "__main__":
    unittest.main(verbosity=2)
