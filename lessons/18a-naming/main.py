MAX_OWNER_LEN = 20  # a constant: SCREAMING_CASE by convention (PEP 8)


class AccountNotFoundError(LookupError):
    pass


class Account:
    def __init__(self, account_id):
        self.id = account_id
        self._owner = ""  # leading underscore: private by convention only

    @property
    def owner(self):
        return self._owner

    def set_owner(self, name):
        if len(name.encode()) > MAX_OWNER_LEN:
            raise ValueError(f"owner {name!r}: longer than {MAX_OWNER_LEN} bytes")
        self._owner = name


class Store:
    def __init__(self):
        self._by_id = {7: Account(7)}

    def find(self, account_id):
        try:
            return self._by_id[account_id]
        except KeyError:
            raise AccountNotFoundError(f"find {account_id}: account not found") from None


s = Store()
a = s.find(7)
a.set_owner("Ana")
print("owner:", a.owner)
try:
    a.set_owner("Anastasia Konstantinova")
except ValueError as e:
    print("too long:", e)

try:
    s.find(8)
except AccountNotFoundError as e:
    print("error:", e)
    print("not found?", isinstance(e, AccountNotFoundError))
