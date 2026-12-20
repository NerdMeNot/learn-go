interface Product {
  name: string;
  stock?: number; // leave it out when we don't know it
}

const products: Product[] = [
  { name: "mug", stock: 0 }, // sold out
  { name: "pen", stock: 12 },
];
console.log(JSON.stringify(products));
