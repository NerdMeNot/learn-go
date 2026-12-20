using System;
using System.Collections.Generic;
using System.Linq;

var invoices = new List<Invoice>
{
    new("INV-1", 120, true),
    new("INV-2", 80, false),
    new("INV-3", 230, true),
};

// Select and Aggregate are generic extension methods: Select<TSource, TResult>.
int paid = invoices.Where(i => i.IsPaid())
    .Select(i => i.Amount)
    .Aggregate(0, (sum, n) => sum + n);
Console.WriteLine($"paid total: {paid}");

List<string> ids = invoices.Select(i => i.Id).ToList();
Console.WriteLine($"ids: [{string.Join(" ", ids)}] ({ids.GetType().Name})");

record Invoice(string Id, int Amount, bool Paid)
{
    public bool IsPaid() => Paid;
}
