import json
from dataclasses import asdict, dataclass


@dataclass
class Product:
    name: str
    stock: int | None = None  # leave it out when we don't know it


products = [Product("mug", 0), Product("pen", 12)]  # the mug is sold out
out = [{k: v for k, v in asdict(p).items() if v is not None} for p in products]
print(json.dumps(out, separators=(",", ":")))
