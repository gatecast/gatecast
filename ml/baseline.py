# Oct 2026 test MAE: median 16.2, hour 16.3, route+hour 17.3, mean 24.5
# Late 15+ min in Oct: risky hours 25.5%, safe hours 11.4%
# Oct, late 15+ min: 74.1% if plane's previous flight was late, 11.7% if not
# Previous flight signal catches 53.3% of late flights (of those with a previous flight)
import pandas as pd

files = ["data/2026-8.csv", "data/2026-9.csv", "data/2026-10.csv"]
df = pd.concat([pd.read_csv(f) for f in files], ignore_index = True)
print("all flights:", df.shape)

df["FL_DATE"] = pd.to_datetime(df["FL_DATE"], format="%m/%d/%Y %I:%M:%S %p")
print(df.columns.tolist())
df = df[df["CANCELLED"] == 0]
df = df.sort_values(["TAIL_NUM", "FL_DATE", "CRS_DEP_TIME"])
df["PREV_ARR_DELAY"] = df.groupby(["TAIL_NUM", "FL_DATE"])["ARR_DELAY"].shift(1)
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

keys = ["HOUR"]
table = train.groupby(keys)["DEP_DELAY"].median().reset_index(name="PRED")
print(table.head())

print("groups:", len(table))

test = test.merge(table, on=keys, how="left")
print("test rows:", len(test))
print("no match:", test["PRED"].isna().sum())

test["PRED"] = test["PRED"].fillna(median_guess)
print("MAE using hour:", mae(test["DEP_DELAY"], test["PRED"]))

train["LATE"] = train["DEP_DELAY"] >= 15
test["LATE"] = test["DEP_DELAY"] >= 15
print("late in train:", train["LATE"].mean())
print("late in test:", test["LATE"].mean())

late_table = train.groupby("HOUR")["LATE"].mean().reset_index(name="LATE_CHANCE")
print(late_table)
test = test.merge(late_table, on="HOUR", how="left")

cutoff = test["LATE_CHANCE"].median()
risky = test[test["LATE_CHANCE"] > cutoff]
safe = test[test["LATE_CHANCE"] <= cutoff]
print("risky hours, actually late:", round(risky["LATE"].mean() * 100, 1), "%")
print("risky share of flights:", round(len(risky) / len(test) * 100, 1), "%")

has_prev = test[test["PREV_ARR_DELAY"].notna()]
prev_late = has_prev[has_prev["PREV_ARR_DELAY"] >= 15]
prev_ok = has_prev[has_prev["PREV_ARR_DELAY"] < 15]
print("has a previous flight:", len(has_prev), "of", len(test))
print("prev late, actually late:", prev_late["LATE"].mean())
print("prev on time, actually late:", prev_ok["LATE"].mean())

caught = prev_late["LATE"].sum()
all_late = has_prev["LATE"].sum()
print("late flights caught:", round(caught / all_late * 100, 1), "%")
