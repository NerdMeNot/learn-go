<?php
const MAX_OWNER_LEN = 20; // constants in UPPER_CASE (PSR-1)

class AccountNotFoundException extends RuntimeException {}

class Account
{
    private string $owner = "";

    public function __construct(public readonly int $id) {}

    public function getOwner(): string
    {
        return $this->owner;
    }

    public function setOwner(string $name): void
    {
        if (strlen($name) > MAX_OWNER_LEN) {
            throw new LengthException(sprintf('owner "%s": longer than %d bytes', $name, MAX_OWNER_LEN));
        }
        $this->owner = $name;
    }
}

class Store
{
    private array $byId;

    public function __construct()
    {
        $this->byId = [7 => new Account(7)];
    }

    public function find(int $id): Account
    {
        return $this->byId[$id] ?? throw new AccountNotFoundException("find $id: account not found");
    }
}

$s = new Store();
$a = $s->find(7);
$a->setOwner("Ana");
echo "owner: ", $a->getOwner(), "\n";
try {
    $a->setOwner("Anastasia Konstantinova");
} catch (LengthException $e) {
    echo "too long: ", $e->getMessage(), "\n";
}
try {
    $s->find(8);
} catch (AccountNotFoundException $e) {
    echo "error: ", $e->getMessage(), "\n";
    echo "not found? ", var_export($e instanceof AccountNotFoundException, true), "\n";
}
