import unittest
from unittest import mock


def welcome(mailer, users):
    for u in users:
        mailer.send(u, "Welcome!")


class WelcomeTest(unittest.TestCase):
    def test_welcome(self):
        mailer = mock.Mock()  # accepts any call and records it
        welcome(mailer, ["ana@example.com", "bo@example.com"])
        mailer.send.assert_has_calls([
            mock.call("ana@example.com", "Welcome!"),
            mock.call("bo@example.com", "Welcome!"),
        ])

    def test_stops_at_failure(self):
        mailer = mock.Mock()
        mailer.send.side_effect = ConnectionError("smtp: 421 try again later")
        with self.assertRaises(ConnectionError):
            welcome(mailer, ["ana@example.com", "bo@example.com"])
        self.assertEqual(mailer.send.call_count, 1)


if __name__ == "__main__":
    unittest.main(verbosity=2)
