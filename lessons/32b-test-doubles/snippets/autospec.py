from unittest import mock


class Mailer:
    def send(self, to, subject):
        raise NotImplementedError


def welcome(mailer, users):
    for u in users:
        mailer.sned(u, "Welcome!")  # a typo


# A plain Mock accepts any attribute, so the typo is recorded as a call to "sned".
loose = mock.Mock()
welcome(loose, ["ana@example.com"])
print("plain Mock, send called:", loose.send.called, "| calls:", loose.mock_calls)

# create_autospec copies Mailer's methods, so the typo is an error.
strict = mock.create_autospec(Mailer, instance=True)
try:
    welcome(strict, ["ana@example.com"])
except AttributeError as e:
    print("autospec:", e)
