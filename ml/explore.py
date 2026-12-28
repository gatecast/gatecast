import pandas as pd

files = ["data/2026-8.csv", "data/2026-9.csv", "data/2026-10.csv"]
df = pd.concat([pd.read_csv(f) for f in files], ignore_index = True)
print("all flights:", df.shape)

airports = ["CMH", "CLE"]
from_ohio = df["ORIGIN"].isin(airports)
to_ohio = df["DEST"].isin(airports)
df = df[from_ohio | to_ohio]
print("Ohio flights:", df.shape)

df = df[df["CANCELLED"] == 0]
df = df.dropna(subset=["DEP_DELAY", "ARR_DELAY"])
print("after cleaning", df.shape)

df["HOUR"] = df["CRS_DEP_TIME"] // 100

print("mean:", df["DEP_DELAY"].mean())
print("median:", df["DEP_DELAY"].median())
print(df.groupby("HOUR")["DEP_DELAY"].agg(["mean", "median", "count"]))