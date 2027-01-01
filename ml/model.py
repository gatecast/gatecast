import pandas as pd
from sklearn.linear_model import LogisticRegression
from sklearn.ensemble import HistGradientBoostingClassifier

# Load three months of BTS on-time data (one CSV per month)
files = ["data/2026-8.csv", "data/2026-9.csv", "data/2026-10.csv"]
df = pd.concat([pd.read_csv(f) for f in files], ignore_index = True)
print("all flights:", df.shape)

df["FL_DATE"] = pd.to_datetime(df["FL_DATE"], format="%m/%d/%Y %I:%M:%S %p")
print(df.columns.tolist())
# Put each plane's flights in order, then use shift(1) to copy the arrival delay of
# its previous flight that day. This runs before the Ohio filter because the
# previous flight is often between two airports outside Ohio.
df = df[df["CANCELLED"] == 0]
df = df.sort_values(["TAIL_NUM", "FL_DATE", "CRS_DEP_TIME"])
df["PREV_ARR_DELAY"] = df.groupby(["TAIL_NUM", "FL_DATE"])["ARR_DELAY"].shift(1)
# Keep only flights that leave from or arrive at Columbus (CMH) or Cleveland (CLE)
airports = ["CMH", "CLE"]
from_ohio = df["ORIGIN"].isin(airports)
to_ohio = df["DEST"].isin(airports)
df = df[from_ohio | to_ohio]
print("Ohio flights:", df.shape)

# Drop flights with no delay recorded (for example, diverted flights)
df = df[df["CANCELLED"] == 0]
df = df.dropna(subset=["DEP_DELAY", "ARR_DELAY"])
print("after cleaning", df.shape)

# CRS_DEP_TIME is the scheduled departure as HHMM, so 1430 // 100 gives hour 14
df["HOUR"] = df["CRS_DEP_TIME"] // 100

df["FL_DATE"] = pd.to_datetime(df["FL_DATE"])
df["MONTH"] = df["FL_DATE"].dt.month

# Learn from Aug and test on Sep, so the scores come from flights
# the baseline has never seen
train = df[df["MONTH"] == 8].copy()
test = df[df["MONTH"] == 9].copy()
print("train:", len(train), "test:", len(test))

for part in [train, test]:
    part["LATE"] = part["DEP_DELAY"] >= 15

    part["HAS_PREV"] = part["PREV_ARR_DELAY"].notna().astype(int)
    part["PREV_ARR_DELAY"] = part["PREV_ARR_DELAY"].fillna(0)
    part["PREV_LATE"] = (part["PREV_ARR_DELAY"] >= 15).astype(int)

print(train[["HOUR", "PREV_ARR_DELAY", "HAS_PREV", "LATE"]].head(10))
print("late in train:", train["LATE"].mean())

features = ["HOUR", "HAS_PREV", "PREV_ARR_DELAY", "PREV_LATE"]

model = HistGradientBoostingClassifier(random_state=0)
model.fit(train[features], train["LATE"])

examples = pd.DataFrame({
    "HOUR": [18, 18],
    "PREV_ARR_DELAY": [0, 60],
    "HAS_PREV": [1, 1],
    "PREV_LATE": [0, 1],
})
chances = model.predict_proba(examples[features])[:, 1]
print("chance of leaving late:", chances)

test["CHANCE"] = model.predict_proba(test[features])[:, 1]

rule_warned = test[test["PREV_ARR_DELAY"] >= 15]
n = len(rule_warned)
print("warnings each:", n)

model_warned = test.nlargest(len(rule_warned), "CHANCE")

def score(name, warned):
    caught = warned["LATE"].sum() / test["LATE"].sum()
    right = warned["LATE"].mean()
    print(name, "caught:", round(caught * 100, 1), "% right:", round(right * 100, 1), "%")

score("rule", rule_warned)
score("model", model_warned)

# flights only one of them warned about
rule_only = rule_warned[~rule_warned.index.isin(model_warned.index)]
model_only = model_warned[~model_warned.index.isin(rule_warned.index)]

def describe(name, flights):
    print(name, "flights:", len(flights))
    print("  actually late:", round(flights["LATE"].mean() * 100, 1), "%")
    print("  typical hour:", flights["HOUR"].median())
    print("  typical previous delay:", flights["PREV_ARR_DELAY"].median())

describe("rule only", rule_only)
describe("model only", model_only)

for k in [500, 1000, 2134, 4000]:
    score(f"top {k}", test.nlargest(k, "CHANCE"))
    score(f" sorted{k}", test.nlargest(k, "PREV_ARR_DELAY"))