import argparse

parser = argparse.ArgumentParser(description="Check the links in a Markdown file.")
parser.add_argument("path")
parser.add_argument("--workers", type=int, default=8)
args = parser.parse_args()
print(f"checking {args.path} with {args.workers} workers")
