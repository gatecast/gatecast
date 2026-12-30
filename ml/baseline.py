# Oct 2026 test MAE: median 16.2, mean 24.2

import pandas as pd

files = ["data/2026-8.csv", "data/2026-9.csv", "data/2026-10.csv"]
df = pd.concat([pd.read_csv(f) for f in files], ignore_index = True)
print("all flights:", df.shape)

df["FL_DATE"] = pd.to_datetime(df["FL_DATE"], format="%m/%d/%Y %I:%M:%S %p")
airports = ["CMH", "CLE"]
from_ohio = df["ORIGIN"].isin(airports)
to_ohio = df["DEST"].isin(airports)
df = df[from_ohio | to_ohio]
print("Ohio flights:", df.shape)

df = df[df["CANCELLED"] == 0]
df = df.dropna(subset=["DEP_DELAY", "ARR_DELAY"])
print("after cleaning", df.shape)

df["HOUR"] = df["CRS_DEP_TIME"] // 100

df["FL_DATE"] = pd.to_datetime(df["FL_DATE"])
df["MONTH"] = df["FL_DATE"].dt.month

train = df[df["MONTH"] < 10].copy()
test = df[df["MONTH"] == 10].copy()
print("train:", len(train), "test:", len(test))

mean_guess = train["DEP_DELAY"].mean()
median_guess = train["DEP_DELAY"].median()

def mae(actual, predicted):
    return (actual - predicted).abs().mean()

print("MAE using mean:", mae(test["DEP_DELAY"], mean_guess))
print("MAE using median:", mae(test["DEP_DELAY"], median_guess))