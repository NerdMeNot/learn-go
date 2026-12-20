class Inventory:
    counts: dict[str, int] | None = None  # declared, never made


inv = Inventory()
print("apples:", inv.counts["apple"])
inv.counts["apple"] = 3
print("apples:", inv.counts["apple"])
