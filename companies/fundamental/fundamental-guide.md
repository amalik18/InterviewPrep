# Fundamental — Interview Study Guide

> **Assessment type:** CodeSignal — SQL, PySpark, Python/Pandas
> **Company context:** Fundamental builds **NEXUS**, a Large Tabular Model (LTM) pre-trained on billions of enterprise tables. They deploy on AWS (SageMaker HyperPod) and serve Fortune 100 companies across finance, healthcare, advertising, and manufacturing. Their stack ingests raw tabular data, learns structure/patterns/dependencies automatically, and returns predictions (regressions + classifications) directly into enterprise data stacks.
> **Why this matters for your assessment:** The SQL/PySpark/Python combo maps directly to their data platform. You are being tested on the exact skills their engineers use daily — transforming messy enterprise tables into clean, queryable datasets at scale.

---

## Table of Contents

- [Part 1: SQL (Deep Dive)](#part-1-sql-deep-dive)
  - [1.1 Window Functions](#11-window-functions-high-priority--almost-always-tested)
  - [1.2 CTEs and Subqueries](#12-ctes-and-subqueries)
  - [1.3 Complex Joins](#13-complex-joins)
  - [1.4 Date Manipulation](#14-date-manipulation)
  - [1.5 Conditional Aggregation & Pivoting](#15-conditional-aggregation--pivoting)
  - [SQL Practice Problems](#sql-practice-problems)
    - [S1: Revenue Trend Analysis](#problem-s1-revenue-trend-analysis-medium)
    - [S2: Customer Retention Cohort](#problem-s2-customer-retention-cohort-hard)
    - [S3: Consecutive Streak Detection](#problem-s3-consecutive-streak-detection-hard)
    - [S4: Year-over-Year Comparison with Rankings](#problem-s4-year-over-year-comparison-with-rankings-medium)
- [Part 2: PySpark (Deep Dive)](#part-2-pyspark-deep-dive)
  - [2.1 Core DataFrame Operations](#21-core-dataframe-operations)
  - [2.2 Window Functions in PySpark](#22-window-functions-in-pyspark)
  - [2.3 Joins in PySpark](#23-joins-in-pyspark)
  - [2.4 Handling Nulls & Data Quality](#24-handling-nulls--data-quality)
  - [2.5 SQL in PySpark](#25-sql-in-pyspark)
  - [2.6 UDFs and Higher-Order Functions](#26-udfs-and-higher-order-functions)
  - [PySpark Practice Problems](#pyspark-practice-problems)
    - [P1: Customer Lifetime Value Pipeline](#problem-p1-customer-lifetime-value-pipeline-medium)
    - [P2: Sessionization](#problem-p2-sessionization-hard)
    - [P3: Data Quality Report](#problem-p3-data-quality-report-medium)
    - [P4: Deduplication with Priority Rules](#problem-p4-deduplication-with-priority-rules-medium-hard)
- [Part 3: Python / Pandas (Deep Dive)](#part-3-python--pandas-deep-dive)
  - [3.1 Data Cleaning Patterns](#31-data-cleaning-patterns)
  - [3.2 Advanced Pandas Operations](#32-advanced-pandas-operations)
  - [3.3 Efficient Python Patterns](#33-efficient-python-patterns)
  - [Python Practice Problems](#python-practice-problems)
    - [Y1: Survey Data Cleaning](#problem-y1-survey-data-cleaning-medium)
    - [Y2: Funnel Analysis](#problem-y2-funnel-analysis-medium)
    - [Y3: Anomaly Detection in Time Series](#problem-y3-anomaly-detection-in-time-series-hard)
- [Part 4: Cross-Reference Cheat Sheet](#part-4-cross-reference-cheat-sheet)
- [Part 5: Backend Engineering — Python/FastAPI Deep Dive](#part-5-backend-engineering--pythonfastapi-deep-dive)
  - [5.1 API Design & Contracts](#51-api-design--contracts)
  - [5.2 Error Handling Philosophy](#52-error-handling-philosophy)
  - [5.3 Configuration & Environment](#53-configuration--environment)
  - [5.4 Logging & Observability](#54-logging--observability)
  - [5.5 Middleware & Cross-Cutting Concerns](#55-middleware--cross-cutting-concerns)
  - [5.6 Testing Strategy](#56-testing-strategy)
  - [5.7 Security Awareness](#57-security-awareness)
  - [5.8 Deployment & Operations](#58-deployment--operations)
- [Part 6: Design Questions — Complete Interview Answers](#part-6-design-questions--complete-interview-answers)
- [Part 7: Test-Day Strategy](#part-7-test-day-strategy)
- [Part 8: 5-Day Prep Plan](#part-8-5-day-prep-plan)

---

# Part 1: SQL (Deep Dive)

## 1.1 Window Functions (HIGH PRIORITY — almost always tested)

Window functions perform calculations across a set of rows related to the current row, without collapsing groups like GROUP BY does.

### Syntax Template
```sql
FUNCTION_NAME(expression) OVER (
    [PARTITION BY column(s)]    -- defines the "window" / group
    [ORDER BY column(s)]        -- defines row ordering within window
    [ROWS/RANGE frame_spec]     -- defines which rows to include
)
```

### Ranking Functions
```sql
-- ROW_NUMBER: unique sequential integer, no ties
-- RANK: same rank for ties, skips next rank(s)
-- DENSE_RANK: same rank for ties, does NOT skip

SELECT
    employee_id,
    department,
    salary,
    ROW_NUMBER() OVER (PARTITION BY department ORDER BY salary DESC) AS row_num,
    RANK()       OVER (PARTITION BY department ORDER BY salary DESC) AS rnk,
    DENSE_RANK() OVER (PARTITION BY department ORDER BY salary DESC) AS dense_rnk
FROM employees;

-- Example output for department='Engineering':
-- salary=120k → row_num=1, rnk=1, dense_rnk=1
-- salary=120k → row_num=2, rnk=1, dense_rnk=1  (tie!)
-- salary=100k → row_num=3, rnk=3, dense_rnk=2  (RANK skips 2, DENSE_RANK doesn't)
```

**Common pattern — "Top N per group":**
```sql
-- Top 3 highest-paid employees per department
WITH ranked AS (
    SELECT *, ROW_NUMBER() OVER (PARTITION BY dept_id ORDER BY salary DESC) AS rn
    FROM employees
)
SELECT * FROM ranked WHERE rn <= 3;
```

### Offset Functions (LAG / LEAD)
```sql
-- LAG: access previous row's value
-- LEAD: access next row's value
SELECT
    date,
    revenue,
    LAG(revenue, 1) OVER (ORDER BY date)  AS prev_day_revenue,
    LEAD(revenue, 1) OVER (ORDER BY date) AS next_day_revenue,
    revenue - LAG(revenue, 1) OVER (ORDER BY date) AS daily_change,
    ROUND(100.0 * (revenue - LAG(revenue, 1) OVER (ORDER BY date))
          / LAG(revenue, 1) OVER (ORDER BY date), 2) AS pct_change
FROM daily_sales;
```

### Cumulative / Rolling Aggregations
```sql
-- Running total
SELECT date, amount,
    SUM(amount) OVER (ORDER BY date ROWS UNBOUNDED PRECEDING) AS running_total
FROM transactions;

-- 7-day rolling average
SELECT date, amount,
    AVG(amount) OVER (
        ORDER BY date
        ROWS BETWEEN 6 PRECEDING AND CURRENT ROW
    ) AS rolling_7d_avg
FROM daily_metrics;

-- Cumulative count of distinct values (tricky — requires subquery)
-- "How many unique customers have we seen up to each date?"
SELECT date,
    COUNT(DISTINCT customer_id) OVER (ORDER BY date ROWS UNBOUNDED PRECEDING)
    -- NOTE: COUNT(DISTINCT) in window functions is NOT supported in all SQL dialects.
    -- Workaround:
FROM orders;

-- Safe workaround for cumulative distinct count:
WITH first_seen AS (
    SELECT customer_id, MIN(order_date) AS first_date
    FROM orders
    GROUP BY customer_id
)
SELECT o.order_date,
       COUNT(f.customer_id) AS cumulative_new_customers
FROM (SELECT DISTINCT order_date FROM orders) o
LEFT JOIN first_seen f ON f.first_date <= o.order_date
GROUP BY o.order_date
ORDER BY o.order_date;
```

### Frame Specifications (often missed)
```sql
-- ROWS BETWEEN ... AND ...
ROWS UNBOUNDED PRECEDING                           -- all rows from start to current
ROWS BETWEEN 3 PRECEDING AND CURRENT ROW           -- sliding window of 4 rows
ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING   -- current to end
ROWS BETWEEN 1 PRECEDING AND 1 FOLLOWING           -- 3-row centered window

-- RANGE vs ROWS:
-- ROWS = physical row count
-- RANGE = logical value range (treats ties as same position)
```

---

## 1.2 CTEs and Subqueries

### Common Table Expressions (WITH clause)
```sql
-- Multi-step CTE pipeline
WITH
-- Step 1: Calculate monthly totals per customer
monthly_totals AS (
    SELECT
        customer_id,
        DATE_TRUNC('month', order_date) AS month,
        SUM(amount) AS monthly_spend,
        COUNT(*) AS order_count
    FROM orders
    GROUP BY customer_id, DATE_TRUNC('month', order_date)
),
-- Step 2: Calculate each customer's average monthly spend
customer_avg AS (
    SELECT
        customer_id,
        AVG(monthly_spend) AS avg_monthly_spend,
        AVG(order_count) AS avg_monthly_orders
    FROM monthly_totals
    GROUP BY customer_id
),
-- Step 3: Segment customers
customer_segments AS (
    SELECT *,
        CASE
            WHEN avg_monthly_spend > 1000 AND avg_monthly_orders > 5 THEN 'VIP'
            WHEN avg_monthly_spend > 500 THEN 'High Value'
            WHEN avg_monthly_spend > 100 THEN 'Medium'
            ELSE 'Low'
        END AS segment
    FROM customer_avg
)
SELECT segment, COUNT(*) AS customer_count, ROUND(AVG(avg_monthly_spend), 2) AS avg_spend
FROM customer_segments
GROUP BY segment
ORDER BY avg_spend DESC;
```

### Recursive CTEs (less common but good to know)
```sql
-- Generate a date series (useful when you need all dates, including those with no data)
WITH RECURSIVE date_series AS (
    SELECT DATE '2024-01-01' AS dt
    UNION ALL
    SELECT dt + INTERVAL '1 day'
    FROM date_series
    WHERE dt < DATE '2024-12-31'
)
SELECT ds.dt, COALESCE(SUM(o.amount), 0) AS daily_revenue
FROM date_series ds
LEFT JOIN orders o ON DATE(o.order_date) = ds.dt
GROUP BY ds.dt;
```

---

## 1.3 Complex Joins

```sql
-- Self-join: Find consecutive days where revenue increased
SELECT a.date, a.revenue AS day_revenue, b.revenue AS next_day_revenue
FROM daily_sales a
JOIN daily_sales b ON b.date = a.date + INTERVAL '1 day'
WHERE b.revenue > a.revenue;

-- Anti-join: Customers who placed an order but never bought product X
SELECT DISTINCT o.customer_id
FROM orders o
LEFT JOIN order_items oi ON o.order_id = oi.order_id AND oi.product_id = 'X'
WHERE oi.order_id IS NULL;

-- Cross join for generating combinations (e.g., all product-store pairs)
SELECT p.product_id, s.store_id
FROM products p
CROSS JOIN stores s
WHERE NOT EXISTS (
    SELECT 1 FROM inventory i
    WHERE i.product_id = p.product_id AND i.store_id = s.store_id
);
-- This finds product-store pairs with no inventory record
```

---

## 1.4 Date Manipulation

```sql
-- DATE_TRUNC (Postgres/Spark) — round down to the start of a period
DATE_TRUNC('month', order_date)    -- 2024-03-15 → 2024-03-01
DATE_TRUNC('quarter', order_date)  -- 2024-03-15 → 2024-01-01
DATE_TRUNC('week', order_date)     -- Monday of that week

-- EXTRACT parts
EXTRACT(YEAR FROM order_date)
EXTRACT(MONTH FROM order_date)
EXTRACT(DOW FROM order_date)       -- day of week (0=Sunday in Postgres)

-- Date arithmetic
order_date + INTERVAL '30 days'
DATEDIFF(end_date, start_date)     -- MySQL/Spark
end_date - start_date              -- Postgres (returns integer days)
AGE(end_date, start_date)          -- Postgres (returns interval)

-- Fiscal quarter mapping
CASE
    WHEN EXTRACT(MONTH FROM dt) BETWEEN 1 AND 3 THEN 'Q1'
    WHEN EXTRACT(MONTH FROM dt) BETWEEN 4 AND 6 THEN 'Q2'
    WHEN EXTRACT(MONTH FROM dt) BETWEEN 7 AND 9 THEN 'Q3'
    ELSE 'Q4'
END AS fiscal_quarter
```

---

## 1.5 Conditional Aggregation & Pivoting

```sql
-- Pivot-style aggregation
SELECT
    product_id,
    SUM(CASE WHEN EXTRACT(QUARTER FROM order_date) = 1 THEN amount ELSE 0 END) AS q1_rev,
    SUM(CASE WHEN EXTRACT(QUARTER FROM order_date) = 2 THEN amount ELSE 0 END) AS q2_rev,
    SUM(CASE WHEN EXTRACT(QUARTER FROM order_date) = 3 THEN amount ELSE 0 END) AS q3_rev,
    SUM(CASE WHEN EXTRACT(QUARTER FROM order_date) = 4 THEN amount ELSE 0 END) AS q4_rev
FROM sales
GROUP BY product_id;

-- Percentage calculations with CASE
SELECT
    department,
    COUNT(*) AS total,
    ROUND(100.0 * SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END) / COUNT(*), 1) AS pct_active,
    ROUND(100.0 * SUM(CASE WHEN status = 'churned' THEN 1 ELSE 0 END) / COUNT(*), 1) AS pct_churned
FROM customers
GROUP BY department;
```

---

## SQL Practice Problems

### Problem S1: Revenue Trend Analysis (Medium)
**Schema:**
```
orders(order_id INT, customer_id INT, order_date DATE, amount DECIMAL)
```

**Task:** For each month in 2024, calculate:
- Total revenue
- Month-over-month revenue change (absolute and percentage)
- 3-month rolling average revenue
- Only include months where revenue exceeded the overall 2024 monthly average

<details>
<summary>Solution</summary>

```sql
WITH monthly AS (
    SELECT
        DATE_TRUNC('month', order_date) AS month,
        SUM(amount) AS revenue
    FROM orders
    WHERE order_date >= '2024-01-01' AND order_date < '2025-01-01'
    GROUP BY DATE_TRUNC('month', order_date)
),
with_metrics AS (
    SELECT
        month,
        revenue,
        revenue - LAG(revenue) OVER (ORDER BY month) AS mom_change,
        ROUND(100.0 * (revenue - LAG(revenue) OVER (ORDER BY month))
              / NULLIF(LAG(revenue) OVER (ORDER BY month), 0), 2) AS mom_pct_change,
        ROUND(AVG(revenue) OVER (
            ORDER BY month ROWS BETWEEN 2 PRECEDING AND CURRENT ROW
        ), 2) AS rolling_3m_avg
    FROM monthly
)
SELECT *
FROM with_metrics
WHERE revenue > (SELECT AVG(revenue) FROM monthly);
```
</details>

---

### Problem S2: Customer Retention Cohort (Hard)
**Schema:**
```
orders(order_id INT, customer_id INT, order_date DATE, amount DECIMAL)
```

**Task:** Build a retention cohort analysis. For each customer's first-purchase month (cohort), find the percentage of customers who returned and made another purchase in each of the following 3 months (month_1, month_2, month_3).

<details>
<summary>Solution</summary>

```sql
WITH first_purchase AS (
    SELECT customer_id, DATE_TRUNC('month', MIN(order_date)) AS cohort_month
    FROM orders
    GROUP BY customer_id
),
monthly_activity AS (
    SELECT DISTINCT customer_id, DATE_TRUNC('month', order_date) AS activity_month
    FROM orders
),
cohort_data AS (
    SELECT
        fp.cohort_month,
        fp.customer_id,
        -- Month offset from cohort
        (EXTRACT(YEAR FROM ma.activity_month) - EXTRACT(YEAR FROM fp.cohort_month)) * 12
        + EXTRACT(MONTH FROM ma.activity_month) - EXTRACT(MONTH FROM fp.cohort_month) AS month_offset
    FROM first_purchase fp
    JOIN monthly_activity ma ON fp.customer_id = ma.customer_id
)
SELECT
    cohort_month,
    COUNT(DISTINCT customer_id) AS cohort_size,
    ROUND(100.0 * COUNT(DISTINCT CASE WHEN month_offset = 1 THEN customer_id END)
          / COUNT(DISTINCT customer_id), 1) AS month_1_retention,
    ROUND(100.0 * COUNT(DISTINCT CASE WHEN month_offset = 2 THEN customer_id END)
          / COUNT(DISTINCT customer_id), 1) AS month_2_retention,
    ROUND(100.0 * COUNT(DISTINCT CASE WHEN month_offset = 3 THEN customer_id END)
          / COUNT(DISTINCT customer_id), 1) AS month_3_retention
FROM cohort_data
GROUP BY cohort_month
ORDER BY cohort_month;
```
</details>

---

### Problem S3: Consecutive Streak Detection (Hard)
**Schema:**
```
daily_metrics(store_id INT, date DATE, revenue DECIMAL, store_avg_annual DECIMAL)
```

**Task:** Find all stores that had **5 or more consecutive days** where daily revenue exceeded their annual average. Return store_id, streak_start_date, streak_end_date, streak_length.

<details>
<summary>Solution</summary>

```sql
WITH above_avg AS (
    SELECT store_id, date,
        -- The "islands and gaps" technique:
        -- Subtract a row_number from the date. Consecutive dates will produce
        -- the same "group_id" value.
        date - (ROW_NUMBER() OVER (PARTITION BY store_id ORDER BY date))::INT AS grp
    FROM daily_metrics
    WHERE revenue > store_avg_annual
),
streaks AS (
    SELECT
        store_id,
        MIN(date) AS streak_start,
        MAX(date) AS streak_end,
        COUNT(*) AS streak_length
    FROM above_avg
    GROUP BY store_id, grp
)
SELECT store_id, streak_start, streak_end, streak_length
FROM streaks
WHERE streak_length >= 5
ORDER BY store_id, streak_start;
```
**Key technique**: The "islands and gaps" method. When you subtract a sequential row number from consecutive dates, the result is constant for each contiguous block, creating a natural grouping key.
</details>

---

### Problem S4: Year-over-Year Comparison with Rankings (Medium)
**Schema:**
```
sales(product_id INT, category VARCHAR, sale_date DATE, revenue DECIMAL)
```

**Task:** For each product category, compare 2024 Q4 revenue with 2023 Q4 revenue. Return category, rev_2023_q4, rev_2024_q4, yoy_growth_pct, and rank categories by 2024 Q4 revenue. Include categories even if they only appear in one year.

<details>
<summary>Solution</summary>

```sql
WITH q4_2023 AS (
    SELECT category, SUM(revenue) AS rev_2023_q4
    FROM sales
    WHERE sale_date >= '2023-10-01' AND sale_date < '2024-01-01'
    GROUP BY category
),
q4_2024 AS (
    SELECT category, SUM(revenue) AS rev_2024_q4
    FROM sales
    WHERE sale_date >= '2024-10-01' AND sale_date < '2025-01-01'
    GROUP BY category
)
SELECT
    COALESCE(a.category, b.category) AS category,
    COALESCE(a.rev_2023_q4, 0) AS rev_2023_q4,
    COALESCE(b.rev_2024_q4, 0) AS rev_2024_q4,
    ROUND(100.0 * (COALESCE(b.rev_2024_q4, 0) - COALESCE(a.rev_2023_q4, 0))
          / NULLIF(a.rev_2023_q4, 0), 2) AS yoy_growth_pct,
    RANK() OVER (ORDER BY COALESCE(b.rev_2024_q4, 0) DESC) AS revenue_rank
FROM q4_2023 a
FULL OUTER JOIN q4_2024 b ON a.category = b.category
ORDER BY revenue_rank;
```
</details>

---

# Part 2: PySpark (Deep Dive)

## 2.1 Core DataFrame Operations

### Creating & Reading DataFrames
```python
from pyspark.sql import SparkSession
from pyspark.sql import functions as F
from pyspark.sql.types import (
    StructType, StructField, StringType, IntegerType,
    DoubleType, DateType, TimestampType, BooleanType
)
from pyspark.sql.window import Window

spark = SparkSession.builder.appName("assessment").getOrCreate()

# Read with explicit schema (safer than inferSchema for production)
schema = StructType([
    StructField("id", IntegerType(), True),
    StructField("name", StringType(), True),
    StructField("amount", DoubleType(), True),
    StructField("date", DateType(), True)
])
df = spark.read.csv("data.csv", header=True, schema=schema)

# Read parquet (preserves types)
df = spark.read.parquet("data.parquet")

# Create from list (useful for testing)
data = [("Alice", 30, 50000), ("Bob", 25, 60000)]
df = spark.createDataFrame(data, ["name", "age", "salary"])
```

### Column Operations
```python
# Multiple ways to reference columns
df.select("name")                    # string
df.select(F.col("name"))            # col() function — most flexible
df.select(df["name"])               # bracket notation
df.select(df.name)                  # dot notation (breaks if col name has spaces)

# Arithmetic & string operations
df.withColumn("bonus", F.col("salary") * 0.1)
df.withColumn("name_upper", F.upper(F.col("name")))
df.withColumn("name_length", F.length(F.col("name")))

# Type casting
df.withColumn("amount_int", F.col("amount").cast(IntegerType()))
df.withColumn("date_parsed", F.to_date(F.col("date_str"), "yyyy-MM-dd"))
df.withColumn("ts", F.to_timestamp(F.col("ts_str"), "yyyy-MM-dd HH:mm:ss"))

# Conditional columns
df.withColumn("tier",
    F.when(F.col("amount") > 1000, "high")
     .when(F.col("amount") > 500, "medium")
     .otherwise("low")
)

# Multiple conditions
df.withColumn("flag",
    F.when(
        (F.col("status") == "active") & (F.col("balance") > 0), "good"
    ).when(
        (F.col("status") == "active") & (F.col("balance") <= 0), "at_risk"
    ).otherwise("inactive")
)
```

### Filtering
```python
# Basic filters
df.filter(F.col("age") > 25)
df.filter((F.col("age") > 25) & (F.col("salary") > 50000))  # AND
df.filter((F.col("dept") == "Eng") | (F.col("dept") == "DS"))  # OR
df.filter(F.col("dept").isin(["Eng", "DS", "PM"]))            # IN list
df.filter(~F.col("status").isin(["deleted", "banned"]))        # NOT IN
df.filter(F.col("name").like("%Smith%"))                       # LIKE
df.filter(F.col("name").rlike("^[A-Z].*"))                     # Regex
df.filter(F.col("email").isNotNull())
df.filter(F.col("date").between("2024-01-01", "2024-12-31"))
```

### Aggregations
```python
# Basic
df.groupBy("category").agg(
    F.count("*").alias("total_orders"),
    F.countDistinct("customer_id").alias("unique_customers"),
    F.sum("amount").alias("total_revenue"),
    F.avg("amount").alias("avg_order_value"),
    F.min("amount").alias("min_order"),
    F.max("amount").alias("max_order"),
    F.stddev("amount").alias("std_dev"),
    F.percentile_approx("amount", 0.5).alias("median_amount"),  # approximate median
    F.collect_list("product_id").alias("products_ordered"),      # array of values
    F.collect_set("product_id").alias("unique_products")         # distinct array
)

# Multiple groupBy columns
df.groupBy("year", "quarter", "region").agg(
    F.sum("revenue").alias("total_revenue")
).orderBy("year", "quarter", "region")

# Aggregation on entire DataFrame (no groupBy)
df.agg(F.sum("amount"), F.avg("amount"), F.count("*")).show()
```

---

## 2.2 Window Functions in PySpark

```python
# Define window specifications
w_dept = Window.partitionBy("department").orderBy(F.col("salary").desc())
w_date = Window.partitionBy("store_id").orderBy("date")
w_running = Window.partitionBy("customer_id").orderBy("order_date") \
                  .rowsBetween(Window.unboundedPreceding, Window.currentRow)

# Rankings
df.withColumn("rank", F.rank().over(w_dept))
df.withColumn("dense_rank", F.dense_rank().over(w_dept))
df.withColumn("row_num", F.row_number().over(w_dept))
df.withColumn("ntile_quartile", F.ntile(4).over(w_dept))

# Offset functions
df.withColumn("prev_revenue", F.lag("revenue", 1).over(w_date))
df.withColumn("next_revenue", F.lead("revenue", 1).over(w_date))
df.withColumn("revenue_2_days_ago", F.lag("revenue", 2).over(w_date))

# Running aggregations
df.withColumn("cumulative_spend", F.sum("amount").over(w_running))
df.withColumn("running_avg", F.avg("amount").over(w_running))
df.withColumn("running_count", F.count("*").over(w_running))

# Rolling window (e.g., 7-day rolling average)
w_rolling = Window.partitionBy("store_id").orderBy("date") \
                  .rowsBetween(-6, Window.currentRow)
df.withColumn("rolling_7d_avg", F.avg("revenue").over(w_rolling))

# Percent of total
w_total = Window.partitionBy("department")
df.withColumn("pct_of_dept_salary",
    F.round(F.col("salary") / F.sum("salary").over(w_total) * 100, 2))
```

---

## 2.3 Joins in PySpark

```python
# Inner join
result = orders.join(customers, orders["customer_id"] == customers["id"], "inner")

# Left join (keep all from left, NULLs from right if no match)
result = orders.join(customers, orders["customer_id"] == customers["id"], "left")

# Left anti join (rows in orders with NO match in returns)
non_returned = orders.join(returns, "order_id", "left_anti")

# Left semi join (rows in orders that HAVE a match in vip_customers — but don't add columns)
vip_orders = orders.join(vip_customers, "customer_id", "left_semi")

# Full outer join
all_data = df_2023.join(df_2024, "product_id", "full")

# Cross join
all_combinations = products.crossJoin(stores)

# Join on multiple columns
result = df1.join(df2,
    (df1["year"] == df2["year"]) & (df1["region"] == df2["region"]),
    "inner"
)

# IMPORTANT: Avoid ambiguous column names after join
# Option 1: Drop duplicate column
result = df1.join(df2, df1["id"] == df2["id"], "inner").drop(df2["id"])
# Option 2: Alias before join
a = df1.alias("a")
b = df2.alias("b")
result = a.join(b, F.col("a.id") == F.col("b.id"))
```

---

## 2.4 Handling Nulls & Data Quality

```python
# Drop nulls
df.na.drop()                               # any null in any column
df.na.drop(how="all")                      # only if ALL columns are null
df.na.drop(subset=["critical_col1", "critical_col2"])
df.na.drop(thresh=3)                       # keep rows with at least 3 non-null values

# Fill nulls
df.na.fill(0)                              # all numeric columns
df.na.fill({"amount": 0, "status": "unknown", "score": -1})

# Conditional null handling
df.withColumn("amount_clean",
    F.when(F.col("amount").isNull(), F.lit(0))
     .when(F.col("amount") < 0, F.lit(0))
     .otherwise(F.col("amount"))
)

# Coalesce — first non-null value
df.withColumn("contact", F.coalesce(F.col("phone"), F.col("email"), F.lit("none")))

# Forward fill (fill nulls with last known value) — not built-in, use window
w = Window.partitionBy("entity_id").orderBy("date") \
          .rowsBetween(Window.unboundedPreceding, Window.currentRow)
df.withColumn("value_ffill", F.last("value", ignorenulls=True).over(w))
```

---

## 2.5 SQL in PySpark

```python
# Register DataFrame as temp view, then query with SQL
df.createOrReplaceTempView("orders")

result = spark.sql("""
    WITH monthly AS (
        SELECT
            customer_id,
            DATE_TRUNC('month', order_date) AS month,
            SUM(amount) AS spend
        FROM orders
        GROUP BY customer_id, DATE_TRUNC('month', order_date)
    )
    SELECT month, AVG(spend) AS avg_spend, COUNT(DISTINCT customer_id) AS customers
    FROM monthly
    GROUP BY month
    ORDER BY month
""")
result.show()
```

---

## 2.6 UDFs and Higher-Order Functions

```python
# Simple UDF
from pyspark.sql.functions import udf

@udf(returnType=StringType())
def categorize_amount(val):
    if val is None:
        return "unknown"
    if val > 1000:
        return "premium"
    elif val > 100:
        return "standard"
    return "budget"

df.withColumn("tier", categorize_amount(F.col("amount")))

# Prefer built-in functions over UDFs when possible (UDFs are slower).
# The above is better written as:
df.withColumn("tier",
    F.when(F.col("amount").isNull(), "unknown")
     .when(F.col("amount") > 1000, "premium")
     .when(F.col("amount") > 100, "standard")
     .otherwise("budget")
)

# Array operations (common in tabular data)
df.withColumn("tags_array", F.split(F.col("tags"), ","))
df.withColumn("first_tag", F.element_at(F.col("tags_array"), 1))
df.withColumn("num_tags", F.size(F.col("tags_array")))
df.withColumn("has_urgent", F.array_contains(F.col("tags_array"), "urgent"))
df.select(F.explode(F.col("tags_array")).alias("tag"))  # one row per array element
```

---

## PySpark Practice Problems

### Problem P1: Customer Lifetime Value Pipeline (Medium)
**Given:** DataFrame `orders` with columns: `order_id`, `customer_id`, `order_date` (date), `amount` (double), `product_category` (string)

**Task:** Write PySpark code to produce a DataFrame with one row per customer containing:
- `customer_id`
- `first_order_date`, `last_order_date`
- `total_spend`, `avg_order_value`
- `total_orders`, `unique_categories`
- `days_as_customer` (last - first order date)
- `spend_rank` (rank by total_spend, descending)

<details>
<summary>Solution</summary>

```python
from pyspark.sql import functions as F
from pyspark.sql.window import Window

clv = orders.groupBy("customer_id").agg(
    F.min("order_date").alias("first_order_date"),
    F.max("order_date").alias("last_order_date"),
    F.sum("amount").alias("total_spend"),
    F.avg("amount").alias("avg_order_value"),
    F.count("order_id").alias("total_orders"),
    F.countDistinct("product_category").alias("unique_categories")
).withColumn(
    "days_as_customer",
    F.datediff(F.col("last_order_date"), F.col("first_order_date"))
)

w = Window.orderBy(F.col("total_spend").desc())
clv = clv.withColumn("spend_rank", F.rank().over(w))

clv.show()
```
</details>

---

### Problem P2: Sessionization (Hard)
**Given:** DataFrame `events` with columns: `user_id`, `event_timestamp` (timestamp), `event_type` (string), `page` (string)

**Task:** Define a "session" as a series of events where no two consecutive events are more than 30 minutes apart. Assign a `session_id` to each event, then calculate per session: duration in minutes, number of events, and number of distinct pages visited.

<details>
<summary>Solution</summary>

```python
from pyspark.sql import functions as F
from pyspark.sql.window import Window

w_user = Window.partitionBy("user_id").orderBy("event_timestamp")

# Step 1: Calculate gap from previous event
with_gap = events.withColumn(
    "prev_ts", F.lag("event_timestamp").over(w_user)
).withColumn(
    "gap_minutes",
    (F.col("event_timestamp").cast("long") - F.col("prev_ts").cast("long")) / 60
)

# Step 2: Flag new sessions (gap > 30 min or first event)
with_flag = with_gap.withColumn(
    "new_session",
    F.when(
        F.col("prev_ts").isNull() | (F.col("gap_minutes") > 30), 1
    ).otherwise(0)
)

# Step 3: Cumulative sum of flags = session_id
w_cumsum = Window.partitionBy("user_id").orderBy("event_timestamp") \
                 .rowsBetween(Window.unboundedPreceding, Window.currentRow)

with_session = with_flag.withColumn(
    "session_num", F.sum("new_session").over(w_cumsum)
).withColumn(
    "session_id", F.concat_ws("_", F.col("user_id"), F.col("session_num"))
)

# Step 4: Aggregate per session
session_stats = with_session.groupBy("user_id", "session_id").agg(
    F.min("event_timestamp").alias("session_start"),
    F.max("event_timestamp").alias("session_end"),
    F.count("*").alias("num_events"),
    F.countDistinct("page").alias("distinct_pages")
).withColumn(
    "duration_minutes",
    F.round(
        (F.col("session_end").cast("long") - F.col("session_start").cast("long")) / 60, 2
    )
)

session_stats.show()
```
</details>

---

### Problem P3: Data Quality Report (Medium)
**Given:** DataFrame `raw_data` with unknown column types (simulating messy enterprise CSV upload)

**Task:** Write a reusable function that takes any DataFrame and returns a data quality report with one row per column showing: column_name, data_type, total_rows, null_count, null_pct, distinct_count, and (for numeric columns) min, max, mean.

<details>
<summary>Solution</summary>

```python
from pyspark.sql import functions as F
from pyspark.sql.types import NumericType
from functools import reduce

def data_quality_report(df):
    total = df.count()
    rows = []

    for field in df.schema.fields:
        c = field.name
        is_numeric = isinstance(field.dataType, NumericType)

        stats = df.agg(
            F.count(F.when(F.col(c).isNull(), 1)).alias("null_count"),
            F.countDistinct(c).alias("distinct_count"),
            *([F.min(c).alias("min_val"),
               F.max(c).alias("max_val"),
               F.round(F.avg(c), 4).alias("mean_val")] if is_numeric else [])
        ).collect()[0]

        row = {
            "column_name": c,
            "data_type": str(field.dataType),
            "total_rows": total,
            "null_count": stats["null_count"],
            "null_pct": round(100.0 * stats["null_count"] / total, 2) if total > 0 else 0,
            "distinct_count": stats["distinct_count"],
            "min_val": str(stats["min_val"]) if is_numeric else None,
            "max_val": str(stats["max_val"]) if is_numeric else None,
            "mean_val": str(stats["mean_val"]) if is_numeric else None,
        }
        rows.append(row)

    return spark.createDataFrame(rows)

report = data_quality_report(raw_data)
report.show(truncate=False)
```
</details>

---

### Problem P4: Deduplication with Priority Rules (Medium-Hard)
**Given:** DataFrame `records` with columns: `entity_id`, `source` (string — "api", "manual", "import"), `updated_at` (timestamp), `name`, `email`, `phone`, `score` (double, nullable)

Multiple sources report data for the same entity. Duplicates exist.

**Task:** Produce one "golden record" per entity using these rules:
1. For each field, prefer the most recent non-null value
2. If timestamps are tied, prefer source priority: manual > api > import
3. For `score`, take the average of all non-null values

<details>
<summary>Solution</summary>

```python
from pyspark.sql import functions as F
from pyspark.sql.window import Window

# Source priority mapping
priority = F.when(F.col("source") == "manual", 1) \
            .when(F.col("source") == "api", 2) \
            .otherwise(3)

records_p = records.withColumn("source_priority", priority)

# Window: most recent first, then best source
w = Window.partitionBy("entity_id") \
          .orderBy(F.col("updated_at").desc(), F.col("source_priority").asc())

# For name, email, phone: take first non-null per priority
# Use first(ignorenulls=True) with a specific window
w_first = Window.partitionBy("entity_id") \
                .orderBy(F.col("updated_at").desc(), F.col("source_priority").asc()) \
                .rowsBetween(Window.unboundedPreceding, Window.unboundedFollowing)

golden = records_p.withColumn("best_name", F.first("name", ignorenulls=True).over(w_first)) \
                  .withColumn("best_email", F.first("email", ignorenulls=True).over(w_first)) \
                  .withColumn("best_phone", F.first("phone", ignorenulls=True).over(w_first))

# Add row number to pick one row per entity
golden = golden.withColumn("rn", F.row_number().over(w)).filter(F.col("rn") == 1)

# Score: average across all sources
avg_scores = records.filter(F.col("score").isNotNull()) \
                    .groupBy("entity_id") \
                    .agg(F.round(F.avg("score"), 2).alias("avg_score"))

# Final join
result = golden.select(
    "entity_id",
    F.col("best_name").alias("name"),
    F.col("best_email").alias("email"),
    F.col("best_phone").alias("phone")
).join(avg_scores, "entity_id", "left")

result.show()
```
</details>

---

# Part 3: Python / Pandas (Deep Dive)

## 3.1 Data Cleaning Patterns

### Handling Messy Types & Formats
```python
import pandas as pd
import numpy as np

# Inconsistent categories
df["status"] = df["status"].str.lower().str.strip()
df["status"] = df["status"].replace({
    "y": "yes", "n": "no", "true": "yes", "false": "no",
    "1": "yes", "0": "no", "active": "yes", "inactive": "no"
})

# Mixed-format numeric columns (e.g., "$1,234.56" or "1234.56" or "N/A")
def parse_currency(val):
    if pd.isna(val):
        return np.nan
    s = str(val).strip().replace("$", "").replace(",", "")
    try:
        return float(s)
    except ValueError:
        return np.nan

df["amount"] = df["amount"].apply(parse_currency)

# Mixed-format dates
df["date"] = pd.to_datetime(df["date"], format="mixed", dayfirst=False, errors="coerce")

# Parsing mixed score columns (e.g., "5", "excellent", "4.5", "very good")
def normalize_score(val):
    if pd.isna(val):
        return np.nan
    val = str(val).strip().lower()
    # Try numeric first
    try:
        return float(val)
    except ValueError:
        pass
    # Text mapping
    mapping = {
        "excellent": 5.0, "very good": 4.0, "good": 3.0,
        "fair": 2.0, "poor": 1.0, "n/a": np.nan
    }
    return mapping.get(val, np.nan)

df["score"] = df["score"].apply(normalize_score)
```

### Deduplication
```python
# Simple: keep last occurrence
df.drop_duplicates(subset=["customer_id"], keep="last")

# Sort first to control which duplicate to keep
df.sort_values(["customer_id", "updated_at"], ascending=[True, False]) \
  .drop_duplicates(subset=["customer_id"], keep="first")

# Advanced: merge duplicates (take max of each column)
df.groupby("customer_id").agg({
    "name": "first",         # take first non-null
    "email": "last",         # take most recent
    "total_spend": "sum",    # sum across dupes
    "last_login": "max"      # most recent date
}).reset_index()
```

### Outlier Detection & Handling
```python
# IQR method
Q1 = df["amount"].quantile(0.25)
Q3 = df["amount"].quantile(0.75)
IQR = Q3 - Q1
lower = Q1 - 1.5 * IQR
upper = Q3 + 1.5 * IQR
df_clean = df[(df["amount"] >= lower) & (df["amount"] <= upper)]

# Z-score method
from scipy import stats
df["z_score"] = np.abs(stats.zscore(df["amount"].dropna()))
df_clean = df[df["z_score"] < 3]

# Cap outliers instead of removing
df["amount_capped"] = df["amount"].clip(lower=lower, upper=upper)
```

---

## 3.2 Advanced Pandas Operations

### Merge / Join Patterns
```python
# Left merge with indicator (useful for debugging)
merged = pd.merge(orders, customers, on="customer_id", how="left", indicator=True)
# _merge column: "both", "left_only", "right_only"
missing = merged[merged["_merge"] == "left_only"]  # orders with no customer match

# Merge on multiple keys
pd.merge(df1, df2, on=["year", "region"], how="inner")

# Merge with different column names
pd.merge(orders, products, left_on="prod_id", right_on="product_id")

# Cross join in pandas
orders.merge(promotions, how="cross")
```

### Reshaping
```python
# Pivot: long to wide
pivot = df.pivot_table(
    values="revenue",
    index="product",
    columns="quarter",
    aggfunc="sum",
    fill_value=0
)

# Melt: wide to long
melted = pd.melt(df,
    id_vars=["product"],
    value_vars=["q1", "q2", "q3", "q4"],
    var_name="quarter",
    value_name="revenue"
)

# Stack / unstack
df.set_index(["region", "year"])["revenue"].unstack("year")
```

### Time Series Operations
```python
# Resample (requires datetime index)
df.set_index("date").resample("M")["amount"].sum()  # monthly sum
df.set_index("date").resample("W")["amount"].mean()  # weekly average

# Rolling calculations
df["rolling_7d"] = df["amount"].rolling(window=7).mean()
df["rolling_30d"] = df["amount"].rolling(window=30).sum()
df["expanding_max"] = df["amount"].expanding().max()

# Shift (equivalent to LAG/LEAD)
df["prev_day"] = df["amount"].shift(1)
df["next_day"] = df["amount"].shift(-1)
df["pct_change"] = df["amount"].pct_change()
```

---

## 3.3 Efficient Python Patterns

```python
# Vectorized operations (FAST) vs loops (SLOW)
# BAD:
for i in range(len(df)):
    df.loc[i, "new"] = df.loc[i, "a"] * df.loc[i, "b"]
# GOOD:
df["new"] = df["a"] * df["b"]

# np.where for conditional columns (faster than apply)
df["flag"] = np.where(df["amount"] > 100, "high", "low")

# np.select for multiple conditions
conditions = [
    df["amount"] > 1000,
    df["amount"] > 100,
    df["amount"] > 0
]
choices = ["premium", "standard", "budget"]
df["tier"] = np.select(conditions, choices, default="free")

# Dictionary mapping (faster than apply for simple lookups)
status_map = {"A": "Active", "I": "Inactive", "P": "Pending"}
df["status_full"] = df["status_code"].map(status_map)

# Collections for counting / grouping
from collections import Counter, defaultdict

word_counts = Counter(text.split())
grouped = defaultdict(list)
for item in data:
    grouped[item["category"]].append(item["value"])
```

---

## Python Practice Problems

### Problem Y1: Survey Data Cleaning (Medium)
**Given:** A DataFrame `survey` with columns:
- `respondent_id` (int)
- `age` (mixed: "25", "twenty-five", "25 years", NaN, -3, 200)
- `satisfaction` (mixed: "5", "very satisfied", "4 points", "N/A", 3.5)
- `income` (mixed: "$50,000", "50000", "$50K", "prefer not to say", NaN)
- `submitted_at` (mixed: "2024-01-15", "01/15/2024", "Jan 15, 2024")

**Task:** Clean all columns. Parse age to numeric (drop invalid values < 0 or > 120). Map satisfaction to a 1-5 float scale. Parse income to numeric. Standardize dates. Return the cleaned DataFrame with a `is_complete` boolean column (True if all fields are non-null after cleaning).

<details>
<summary>Solution</summary>

```python
import pandas as pd
import numpy as np
import re

def clean_survey(survey):
    df = survey.copy()

    # --- AGE ---
    def parse_age(val):
        if pd.isna(val):
            return np.nan
        s = str(val).strip().lower()
        # Try to extract a number
        nums = re.findall(r'\d+', s)
        if nums:
            age = int(nums[0])
            return age if 0 < age <= 120 else np.nan
        # Word-to-number (simple cases)
        word_map = {"twenty-five": 25, "thirty": 30, "forty": 40, "fifty": 50}
        return word_map.get(s, np.nan)

    df["age"] = df["age"].apply(parse_age)

    # --- SATISFACTION ---
    def parse_satisfaction(val):
        if pd.isna(val):
            return np.nan
        s = str(val).strip().lower().replace(" points", "").replace("pts", "")
        try:
            v = float(s)
            return v if 1 <= v <= 5 else np.nan
        except ValueError:
            pass
        sat_map = {
            "very satisfied": 5.0, "satisfied": 4.0,
            "neutral": 3.0, "dissatisfied": 2.0,
            "very dissatisfied": 1.0, "n/a": np.nan
        }
        return sat_map.get(s, np.nan)

    df["satisfaction"] = df["satisfaction"].apply(parse_satisfaction)

    # --- INCOME ---
    def parse_income(val):
        if pd.isna(val):
            return np.nan
        s = str(val).strip().lower().replace("$", "").replace(",", "")
        if "prefer" in s or "n/a" in s:
            return np.nan
        # Handle "50k" → 50000
        if s.endswith("k"):
            try:
                return float(s[:-1]) * 1000
            except ValueError:
                return np.nan
        try:
            return float(s)
        except ValueError:
            return np.nan

    df["income"] = df["income"].apply(parse_income)

    # --- DATE ---
    df["submitted_at"] = pd.to_datetime(df["submitted_at"], format="mixed", errors="coerce")

    # --- COMPLETENESS ---
    df["is_complete"] = df[["age", "satisfaction", "income", "submitted_at"]].notna().all(axis=1)

    return df

cleaned = clean_survey(survey)
```
</details>

---

### Problem Y2: Funnel Analysis (Medium)
**Given:** DataFrame `events` with columns: `user_id`, `timestamp`, `event_type`

Event types form a funnel: "page_view" -> "add_to_cart" -> "checkout_start" -> "purchase"

**Task:** Calculate:
1. Total unique users at each funnel stage
2. Conversion rate from each stage to the next
3. Overall conversion rate (page_view -> purchase)
4. Median time (in minutes) between each consecutive stage per user

<details>
<summary>Solution</summary>

```python
import pandas as pd
import numpy as np

funnel_order = ["page_view", "add_to_cart", "checkout_start", "purchase"]

def funnel_analysis(events):
    df = events.copy()
    df["timestamp"] = pd.to_datetime(df["timestamp"])

    # 1. Unique users at each stage
    stage_users = {}
    for stage in funnel_order:
        stage_users[stage] = df[df["event_type"] == stage]["user_id"].nunique()

    # 2. Conversion rates stage-to-stage
    conversions = {}
    for i in range(len(funnel_order) - 1):
        curr, nxt = funnel_order[i], funnel_order[i + 1]
        rate = stage_users[nxt] / stage_users[curr] * 100 if stage_users[curr] > 0 else 0
        conversions[f"{curr} → {nxt}"] = round(rate, 2)

    # 3. Overall conversion
    overall = stage_users["purchase"] / stage_users["page_view"] * 100 if stage_users["page_view"] > 0 else 0
    conversions["overall"] = round(overall, 2)

    # 4. Median time between stages
    # Get first occurrence of each event type per user
    first_events = df.sort_values("timestamp").groupby(["user_id", "event_type"]) \
                     .first().reset_index()

    pivot = first_events.pivot(index="user_id", columns="event_type", values="timestamp")

    time_between = {}
    for i in range(len(funnel_order) - 1):
        curr, nxt = funnel_order[i], funnel_order[i + 1]
        if curr in pivot.columns and nxt in pivot.columns:
            diff = (pivot[nxt] - pivot[curr]).dt.total_seconds() / 60
            diff = diff.dropna()
            diff = diff[diff > 0]  # only valid transitions
            time_between[f"{curr} → {nxt}"] = round(diff.median(), 2)

    return {
        "stage_users": stage_users,
        "conversion_rates": conversions,
        "median_minutes_between_stages": time_between
    }

results = funnel_analysis(events)
```
</details>

---

### Problem Y3: Anomaly Detection in Time Series (Hard)
**Given:** DataFrame `metrics` with columns: `entity_id`, `date`, `metric_value`

**Task:** For each entity, flag dates where the metric value is anomalous using the following rule: a value is anomalous if it deviates from the **21-day centered rolling median** by more than **3x the rolling MAD** (median absolute deviation). Return the original DataFrame with additional columns: `rolling_median`, `rolling_mad`, `is_anomaly`.

<details>
<summary>Solution</summary>

```python
import pandas as pd
import numpy as np

def detect_anomalies(metrics):
    df = metrics.copy()
    df = df.sort_values(["entity_id", "date"])

    def process_entity(group):
        g = group.copy()

        # 21-day centered rolling median
        g["rolling_median"] = g["metric_value"].rolling(
            window=21, center=True, min_periods=11
        ).median()

        # Rolling MAD (median absolute deviation)
        g["rolling_mad"] = g["metric_value"].rolling(
            window=21, center=True, min_periods=11
        ).apply(lambda x: np.median(np.abs(x - np.median(x))), raw=True)

        # Anomaly flag
        deviation = np.abs(g["metric_value"] - g["rolling_median"])
        threshold = 3 * g["rolling_mad"]
        # Avoid flagging when MAD is 0 (constant data)
        g["is_anomaly"] = (deviation > threshold) & (g["rolling_mad"] > 0)

        return g

    result = df.groupby("entity_id", group_keys=False).apply(process_entity)
    return result

flagged = detect_anomalies(metrics)
```
</details>

---

# Part 4: Cross-Reference Cheat Sheet

| Task | SQL | PySpark | Pandas |
|------|-----|---------|--------|
| Filter rows | `WHERE x > 5` | `.filter(F.col("x") > 5)` | `df[df["x"] > 5]` |
| Filter nulls | `WHERE x IS NOT NULL` | `.filter(F.col("x").isNotNull())` | `df[df["x"].notna()]` |
| Group + count | `GROUP BY x` + `COUNT(*)` | `.groupBy("x").count()` | `df.groupby("x").size()` |
| Group + multi-agg | `GROUP BY x` + `SUM/AVG/...` | `.groupBy("x").agg(F.sum("y"), F.avg("z"))` | `df.groupby("x").agg({"y":"sum","z":"mean"})` |
| Window rank | `RANK() OVER(PARTITION BY...ORDER BY...)` | `F.rank().over(Window.partitionBy(...).orderBy(...))` | `df.groupby(...)[col].rank()` |
| Lag / previous row | `LAG(x,1) OVER(ORDER BY...)` | `F.lag("x",1).over(w)` | `df["x"].shift(1)` |
| Running total | `SUM(x) OVER(ORDER BY... ROWS UNBOUNDED PRECEDING)` | `F.sum("x").over(w_running)` | `df["x"].expanding().sum()` |
| Rolling average | `AVG(x) OVER(ROWS BETWEEN 6 PRECEDING AND CURRENT ROW)` | `F.avg("x").over(w_rolling)` | `df["x"].rolling(7).mean()` |
| Join (inner) | `A JOIN B ON A.id = B.id` | `a.join(b, "id", "inner")` | `pd.merge(a, b, on="id")` |
| Anti-join | `LEFT JOIN ... WHERE B.id IS NULL` | `a.join(b, "id", "left_anti")` | `a[~a["id"].isin(b["id"])]` |
| Null fill | `COALESCE(x, 0)` | `.na.fill({"x": 0})` | `df["x"].fillna(0)` |
| New column | `SELECT x*2 AS y` | `.withColumn("y", F.col("x")*2)` | `df["y"] = df["x"]*2` |
| Conditional col | `CASE WHEN...THEN...END` | `F.when(...).when(...).otherwise(...)` | `np.where(cond, a, b)` |
| Deduplicate | `DISTINCT` / `ROW_NUMBER()` | `.dropDuplicates(["key"])` | `.drop_duplicates("key")` |
| Sort | `ORDER BY x DESC` | `.orderBy(F.col("x").desc())` | `.sort_values("x", ascending=False)` |
| String lower | `LOWER(x)` | `F.lower("x")` | `df["x"].str.lower()` |
| Date truncate | `DATE_TRUNC('month', x)` | `F.date_trunc("month", "x")` | `df["x"].dt.to_period("M")` |
| Explode array | `UNNEST(x)` / `LATERAL` | `F.explode("x")` | `df.explode("x")` |
| Pivot | `CASE WHEN + GROUP BY` | `.groupBy().pivot().agg()` | `pd.pivot_table(...)` |
| Count distinct | `COUNT(DISTINCT x)` | `F.countDistinct("x")` | `df["x"].nunique()` |

---

# Part 5: Backend Engineering — Python/FastAPI Deep Dive

> This section covers senior/staff-level backend engineering concepts with Python and FastAPI. Even for data-focused roles, demonstrating backend design sensibility — API contracts, error handling, testing, and deployment — signals engineering maturity and distinguishes you from candidates who only know data transformation.

## 5.1 API Design & Contracts

### Why This Matters at Staff Level
Mid-level engineers build endpoints. Staff engineers design **contracts** — the agreement between your API and every client that will ever consume it. A poorly designed contract creates tech debt that compounds with every new consumer.

### Versioning

```python
router = APIRouter(prefix="/v1/tasks", tags=["Tasks"])
```

**What it does**: Prefixes every route in this router with `/v1/tasks`.

**Why it matters**: Once a client integrates with your API, changing the response shape or removing a field is a **breaking change**. Versioning lets you evolve the API without breaking existing clients.

**Two main strategies**:
- **URL-based** (`/v1/tasks`): Simple, visible, easy to route. Most common. This is what you should default to in an interview.
- **Header-based** (`Accept: application/vnd.myapi.v2+json`): Cleaner URLs, but harder to test in a browser and more complex to route.

**What to say in an interview**: "I'd version from day one. It costs almost nothing upfront but saves you from painful migrations later. URL-based is my default because it's explicit and easy to route at the load balancer level."

### Consistent Error Format

```python
# Instead of this (inconsistent):
raise HTTPException(status_code=404, detail="Task not found")
# Sometimes returns: {"detail": "Task not found"}
# Sometimes returns: {"error": "not found"}
# Sometimes returns: a plain string

# Do this (consistent):
class AppException(Exception):
    def __init__(self, status_code: int, detail: str, error_code: str):
        self.status_code = status_code
        self.detail = detail
        self.error_code = error_code
```

**Why it matters**: Every consumer of your API (frontend, mobile app, third-party integration) needs to write error handling code. If your errors are inconsistent, every client has to write special cases. A consistent error envelope means clients can write **one** error handler.

**The error envelope pattern**:
```json
{
    "detail": "Task with id 42 not found",
    "error_code": "TASK_NOT_FOUND",
    "timestamp": "2025-01-15T10:30:00"
}
```

- `detail`: Human-readable message for logging/debugging
- `error_code`: Machine-readable code that clients can `switch` on. This is critical — clients shouldn't parse human-readable strings to determine error type.
- `timestamp`: When the error occurred. Useful for debugging across time zones and correlating with server logs.

**What to say**: "I always define a structured error envelope. It lets frontend developers write a single error handler instead of special-casing every endpoint."

### PUT vs PATCH

```python
# PUT — replaces the ENTIRE resource
@router.put("/{task_id}")
def replace_task(task_id: int, task: TaskCreate):
    # Every field is required. Missing fields are set to defaults.
    # If you don't send "description", it becomes None.
    ...

# PATCH — updates ONLY the fields you send
@router.patch("/{task_id}")
def update_task(task_id: int, task_update: TaskUpdate):
    # Only fields present in the request body are changed.
    # Everything else stays the same.
    update_data = task_update.model_dump(exclude_unset=True)
    ...
```

**The key line**: `task_update.model_dump(exclude_unset=True)`

- `model_dump()` converts the Pydantic model to a dictionary
- `exclude_unset=True` is the critical part — it only includes fields the client **actually sent**. If the client sends `{"title": "New title"}`, this returns `{"title": "New title"}` — not `{"title": "New title", "description": None, "priority": None, "completed": None}`.
- Without `exclude_unset=True`, you'd accidentally null out every field the client didn't send.

**Why the practice project uses PATCH**: Because partial updates are what 90% of real-world UIs need. A user editing just the title shouldn't have to re-send every field.

**What to say**: "This is technically PATCH semantics since we're doing partial updates. PUT would require the client to send the complete resource, which is rarely what you want in practice."

### Pagination

```python
@router.get("/", response_model=list[TaskResponse])
def list_tasks(
    skip: int = Query(0, ge=0),      # offset — how many to skip
    limit: int = Query(10, ge=1, le=100),  # page size — capped at 100
):
    results = list(tasks_db.values())
    return results[skip : skip + limit]
```

**Line by line**:
- `Query(0, ge=0)`: `Query()` tells FastAPI this is a query parameter (not path). `ge=0` means "greater than or equal to 0" — you can't skip a negative number of items.
- `Query(10, ge=1, le=100)`: Default page size of 10, minimum 1, maximum 100. The max cap prevents a client from requesting `?limit=1000000` and crashing your server.
- `results[skip : skip + limit]`: Python slice. `skip=20, limit=10` returns items 20-29.

**Two pagination strategies**:

**Offset-based** (what we use): Simple, stateless, works with any database. Problem: if items are inserted/deleted between pages, you can miss items or see duplicates. Also, `OFFSET 100000` is slow in SQL.

**Cursor-based**: Instead of `skip=20`, you send `after=last_item_id`. The server returns items after that ID. No missed items, constant performance regardless of page depth. More complex to implement.

**What to say**: "I'm using offset pagination for simplicity here. In production with large datasets, I'd switch to cursor-based pagination because offset gets slow at depth and can produce inconsistent results during concurrent writes."

---

## 5.2 Error Handling Philosophy

### Custom Exception Hierarchy

```python
class AppException(Exception):
    """Base application exception with structured error response."""
    def __init__(self, status_code: int, detail: str, error_code: str):
        self.status_code = status_code
        self.detail = detail
        self.error_code = error_code
```

**Why a base class?**: Every custom exception inherits from `AppException`. This means you only need **one** exception handler registered with FastAPI that catches all your custom errors. Without this, you'd need a separate handler for every error type.

```python
class NotFoundException(AppException):
    def __init__(self, resource: str, resource_id: int):
        super().__init__(
            status_code=404,
            detail=f"{resource} with id {resource_id} not found",
            error_code=f"{resource.upper()}_NOT_FOUND",
        )
```

**Why parameterized**: `NotFoundException("Task", 42)` produces:
- `detail`: "Task with id 42 not found"
- `error_code`: "TASK_NOT_FOUND"

The same class works for any resource — `NotFoundException("User", 7)` produces "USER_NOT_FOUND". You don't need `TaskNotFoundException`, `UserNotFoundException`, etc.

```python
class ExternalServiceException(AppException):
    def __init__(self, service: str, detail: str = "Service unavailable"):
        super().__init__(
            status_code=502,
            detail=f"External service '{service}' failed: {detail}",
            error_code="EXTERNAL_SERVICE_ERROR",
        )
```

**Why 502 and not 500?**:
- **500** means "our code broke" — the bug is in your service
- **502** means "an upstream dependency broke" — the bug is in something you called

This distinction is critical for on-call engineers. A spike in 500s means "look at our code." A spike in 502s means "check our dependencies." Using the wrong code sends engineers hunting in the wrong place.

### The Exception Handler

```python
async def app_exception_handler(request: Request, exc: AppException):
    return JSONResponse(
        status_code=exc.status_code,
        content={
            "detail": exc.detail,
            "error_code": exc.error_code,
            "timestamp": datetime.utcnow().isoformat(),
        },
    )
```

**How it works**: FastAPI lets you register functions that intercept specific exception types before they become responses. When any code raises an `AppException` (or any subclass), this function catches it and converts it to a clean JSON response.

**Registration**:
```python
app.add_exception_handler(AppException, app_exception_handler)
```

This single line handles `NotFoundException`, `ExternalServiceException`, and any future exceptions you add — because they all inherit from `AppException`.

### 4xx vs 5xx — The Mental Model

| Code | Meaning | Who's at fault? | Example |
|---|---|---|---|
| 400 | Bad Request | Client sent garbage | Malformed JSON body |
| 404 | Not Found | Client asked for something that doesn't exist | `GET /tasks/9999` |
| 409 | Conflict | Client's request conflicts with current state | Duplicate username |
| 422 | Unprocessable Entity | Client's JSON is valid but content fails validation | `{"title": ""}` with min_length=1 |
| 429 | Too Many Requests | Client is sending too fast | Rate limited |
| 500 | Internal Server Error | Server bug | Unhandled exception in your code |
| 502 | Bad Gateway | Upstream service returned an error | External API returned 500 |
| 504 | Gateway Timeout | Upstream service didn't respond in time | External API hung |

**Why FastAPI uses 422 instead of 400**: FastAPI follows RFC 4918. The request body is syntactically valid JSON (so it's not "bad" in the HTTP sense), but the content fails semantic validation. This is a nuanced distinction that shows you understand HTTP standards.

---

## 5.3 Configuration & Environment

### Pydantic BaseSettings

```python
from pydantic_settings import BaseSettings

class Settings(BaseSettings):
    app_name: str = "Task Manager API"
    debug: bool = False
    external_api_url: str = "https://jsonplaceholder.typicode.com"
    api_timeout: float = 10.0

    class Config:
        env_file = ".env"

settings = Settings()
```

**Line by line**:

- `class Settings(BaseSettings)`: Inherits from `BaseSettings`, which automatically reads environment variables. Field `external_api_url` maps to env var `EXTERNAL_API_URL` (uppercased automatically).
- Each field has a type and a default. If the env var isn't set, the default is used. If the env var IS set, it overrides the default.
- `debug: bool = False`: Pydantic automatically coerces `DEBUG=true`, `DEBUG=1`, `DEBUG=True` all to Python `True`.
- `class Config: env_file = ".env"`: Also reads from a `.env` file in the project root for local development. In production, you'd set real env vars instead.
- `settings = Settings()`: Instantiated once at module level. Imported everywhere else as `from config import settings`.

**Why this matters**:

```python
# BAD — hardcoded values
client = httpx.Client(base_url="https://jsonplaceholder.typicode.com", timeout=10.0)

# GOOD — config-driven
client = httpx.Client(base_url=settings.external_api_url, timeout=settings.api_timeout)
```

The config-driven version can be changed per environment (dev, staging, production) without modifying code. In production, you'd set `EXTERNAL_API_URL=https://real-api.internal.company.com`.

**What to say**: "Configuration lives in environment variables, loaded through Pydantic BaseSettings for type safety. In production, these come from the deployment environment or a secrets manager like HashiCorp Vault. Locally I use a `.env` file that's gitignored."

---

## 5.4 Logging & Observability

### Logging Setup

```python
import logging
logging.basicConfig(
    level=logging.DEBUG if settings.debug else logging.INFO,
    format="%(asctime)s | %(levelname)s | %(name)s | %(message)s",
)
logger = logging.getLogger(__name__)
```

**Line by line**:

- `logging.basicConfig(...)`: Configures the root logger. This only needs to happen once, typically in `main.py`.
- `level=logging.DEBUG if settings.debug else logging.INFO`: In debug mode, log everything. In production, skip DEBUG-level noise. This is driven by the config system.
- `format=...`: The log format. `%(asctime)s` is the timestamp, `%(name)s` is which module emitted the log (critical for debugging), `%(message)s` is the actual message.
- `logger = logging.getLogger(__name__)`: Creates a logger named after the current module. If this is in `routes.py`, the logger name is `routes`. This means you can filter logs by module.

### Structured Logging Context

```python
logger.info("Task created", extra={"task_id": new_id, "title": task.title})
logger.error("External API failed", exc_info=True)
```

- `extra={...}`: Attaches structured metadata to the log entry. In production with a JSON log formatter, this becomes:
  ```json
  {"message": "Task created", "task_id": 42, "title": "Buy groceries", "level": "INFO"}
  ```
  This is searchable in tools like Datadog, Splunk, or CloudWatch. You can query "show me all logs where task_id=42" instead of grepping through text.
- `exc_info=True`: Includes the full Python traceback in the log. Only use this in `except` blocks. Without it, you just get the error message. With it, you get the complete stack trace — essential for debugging production issues.

**Why `logging` instead of `print()`**:
- `print()` goes to stdout with no metadata — no timestamp, no level, no module name
- `print()` can't be filtered — you can't turn off debug prints without deleting them
- `print()` can't be routed — you can't send errors to one file and info to another
- `logging` integrates with monitoring tools; `print()` doesn't

### Request ID Middleware

```python
@app.middleware("http")
async def request_id_middleware(request: Request, call_next):
    request_id = str(uuid.uuid4())
    request.state.request_id = request_id
    response = await call_next(request)
    response.headers["X-Request-ID"] = request_id
    return response
```

**Line by line**:

- `@app.middleware("http")`: Registers this function to run on EVERY HTTP request, before and after the route handler.
- `request_id = str(uuid.uuid4())`: Generates a unique ID like `"a3f8b2c1-..."`. Every request gets its own ID.
- `request.state.request_id = request_id`: Stores the ID on the request object so route handlers and other middleware can access it. `request.state` is FastAPI's way of attaching custom data to a request.
- `response = await call_next(request)`: This is the key line — it calls the actual route handler (and any other middleware in the chain). Everything before this line runs before the route; everything after runs after.
- `response.headers["X-Request-ID"] = request_id`: Adds the ID to the response headers so the client can reference it in bug reports ("I got an error, my request ID was X").

**Why this matters**: In a microservices architecture, a single user action might hit 5 services. If you propagate the request ID across services, you can trace a single request through your entire system. This is the foundation of **distributed tracing**.

### The Observability Stack

Mention these three pillars:

- **Logs** (what happened): Structured JSON logs -> Datadog/Splunk/CloudWatch. Tell you the narrative of what your code did.
- **Metrics** (how much/how fast): Prometheus/StatsD -> Grafana dashboards. Numbers like request count, error rate, latency P50/P95/P99.
- **Traces** (the path of a request): OpenTelemetry -> Jaeger/Zipkin. Shows how a request flows through your system, with timing for each step.

**What to say**: "I think about observability in three layers: logs tell me what happened, metrics tell me if something is wrong, and traces tell me where the bottleneck is. For this API, I'd start with structured logging and basic metrics (request count, error rate, latency percentiles), then add tracing if we go multi-service."

---

## 5.5 Middleware & Cross-Cutting Concerns

### CORS (Cross-Origin Resource Sharing)

```python
from fastapi.middleware.cors import CORSMiddleware

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],       # Which domains can call your API
    allow_credentials=True,    # Allow cookies/auth headers
    allow_methods=["*"],       # Which HTTP methods are allowed
    allow_headers=["*"],       # Which request headers are allowed
)
```

**What CORS is**: Browsers block JavaScript from making requests to a different domain than the one that served the page. If your frontend is at `app.example.com` and your API is at `api.example.com`, the browser blocks the request unless the API explicitly says "I allow requests from `app.example.com`."

**Line by line**:
- `allow_origins=["*"]`: Allows ANY domain to call your API. Fine for development, **dangerous in production** — allows any website to make authenticated requests to your API.
- Production version: `allow_origins=["https://app.example.com", "https://admin.example.com"]`
- `allow_credentials=True`: Allows the browser to send cookies and `Authorization` headers. Without this, auth doesn't work cross-origin.
- `allow_methods=["*"]`: Allows all HTTP methods. You could restrict to `["GET", "POST"]` if you wanted.
- `allow_headers=["*"]`: Allows all request headers. In practice, you might restrict this to `["Authorization", "Content-Type"]`.

**What to say**: "I'm using a permissive CORS config for development. In production, I'd lock `allow_origins` to our specific frontend domains and restrict methods and headers to only what's needed."

### Rate Limiting

You don't need to implement this, but know the concepts:

- **Token bucket algorithm**: Each client gets a "bucket" of tokens (e.g., 100). Each request costs 1 token. Tokens refill at a fixed rate (e.g., 10/second). When the bucket is empty, requests get `429 Too Many Requests`.
- **Per-key vs per-IP**: API key-based is more accurate; IP-based is simpler but can block users behind shared NATs.
- **Implementation**: Use `slowapi` library for FastAPI, or handle at the load balancer/API gateway level.

**What to say**: "I'd implement rate limiting at the API gateway level in production, with per-API-key limits. For a simpler setup, `slowapi` integrates directly with FastAPI. The response should include `Retry-After` and `X-RateLimit-Remaining` headers so clients can back off gracefully."

---

## 5.6 Testing Strategy

### The Three-Tier Testing Model

```
+--------------------------------------+
|        End-to-End Tests              |  Few — slow, brittle, high confidence
|    (real server, real database)       |
+--------------------------------------+
|        Integration Tests             |  Many — fast, reliable, high signal
|    (TestClient, mocked externals)    |  <-- FOCUS HERE for APIs
+--------------------------------------+
|          Unit Tests                  |  Many — fastest, isolated
|    (pure functions, model validation)|
+--------------------------------------+
```

**Why integration tests are the sweet spot for APIs**: They test the full request/response cycle (routing, validation, serialization, error handling) without needing a running server or real database. The `TestClient` runs your app in-process, which makes tests fast and deterministic.

### Fixtures Explained

```python
@pytest.fixture(autouse=True)
def clean_db():
    reset_db()
    yield
    reset_db()
```

- `@pytest.fixture`: Marks this function as a reusable setup/teardown block that tests can request.
- `autouse=True`: This fixture runs automatically before EVERY test in this file (and its subdirectories, since it's in `conftest.py`), even if the test doesn't explicitly request it.
- `reset_db()`: Clears all data before the test runs — ensures each test starts with a clean state.
- `yield`: This is the dividing line. Everything before `yield` is **setup** (runs before the test). Everything after `yield` is **teardown** (runs after the test, even if the test fails).
- The second `reset_db()` after `yield`: Cleanup. Not strictly necessary here since the next test's setup will also reset, but it's good practice — if the test suite is interrupted, you don't leave garbage behind.

```python
@pytest.fixture
def client():
    return TestClient(app)
```

- `TestClient(app)`: Creates an HTTP client that sends requests directly to your FastAPI app without starting a server. Under the hood, it uses `httpx` to make requests that go through FastAPI's full middleware and routing stack.
- Tests that need to make HTTP requests declare `client` as a parameter: `def test_something(self, client):`.

```python
@pytest.fixture
def sample_task(client):
    resp = client.post("/tasks/", json={
        "title": "Sample task",
        "description": "For testing",
        "priority": "high",
    })
    return resp.json()
```

- This fixture **depends on another fixture** (`client`). Pytest handles the dependency chain automatically.
- It creates a task and returns the response data. Tests that need an existing task in the database can use `sample_task` instead of repeating the setup code.
- Fixtures compose: `def test_update(self, client, sample_task):` — pytest creates the client, then uses it to create the sample task, then runs your test.

### Test Design Principles

```python
class TestCreateTask:
    def test_create_valid_task(self, client):
        resp = client.post("/tasks/", json={
            "title": "Write tests",
            "priority": "high",
        })
        assert resp.status_code == 201
        data = resp.json()
        assert data["title"] == "Write tests"
        assert data["priority"] == "high"
        assert data["completed"] is False
        assert "id" in data
```

**Why class-based grouping**: Organizing tests into classes by endpoint/feature makes test output readable. When `pytest -v` runs, you see:
```
TestCreateTask::test_create_valid_task PASSED
TestCreateTask::test_create_task_empty_title_returns_422 PASSED
TestGetTask::test_get_nonexistent_task_returns_404 PASSED
```

**Why multiple asserts**: Each assert tests a different aspect of the response. Status code, response body, default values, presence of generated fields. If any fails, the test name + assertion tells you exactly what broke.

**Descriptive test names**: `test_create_task_empty_title_returns_422` tells you the input (empty title), the action (create), and the expected outcome (422). You can read the test name and understand the requirement without reading the test body.

### Mocking External Dependencies

```python
def _mock_client(fake_data=FAKE_TODOS):
    mock = MagicMock(spec=httpx.Client)
    mock_resp = MagicMock()
    mock_resp.json.return_value = fake_data
    mock_resp.raise_for_status.return_value = None
    mock.get.return_value = mock_resp
    return mock
```

**Line by line**:

- `MagicMock(spec=httpx.Client)`: Creates a fake object that looks like an `httpx.Client`. The `spec=` part means it will raise `AttributeError` if you try to call a method that doesn't exist on the real class — catches typos in your code.
- `mock_resp = MagicMock()`: A fake HTTP response object.
- `mock_resp.json.return_value = fake_data`: When the code calls `response.json()`, it returns our fake data instead of making a real HTTP call.
- `mock_resp.raise_for_status.return_value = None`: When the code calls `response.raise_for_status()`, it does nothing (simulating a successful response). If we wanted to simulate a failure, we'd set `side_effect = httpx.HTTPStatusError(...)`.
- `mock.get.return_value = mock_resp`: When the code calls `client.get("/todos")`, it returns our fake response.

```python
def test_fetch_todos(self, client):
    from main import app
    from external_routes import get_http_client

    app.dependency_overrides[get_http_client] = _mock_client

    resp = client.get("/external/todos?limit=2")
    assert resp.status_code == 200

    app.dependency_overrides.clear()
```

- `app.dependency_overrides[get_http_client] = _mock_client`: This is FastAPI's dependency injection override. Normally, `Depends(get_http_client)` calls the real function that creates a real HTTP client. This line says "whenever `get_http_client` is needed, use `_mock_client` instead."
- This is why dependency injection matters — without `Depends()`, you'd have to monkey-patch imports or use complex mocking. With `Depends()`, testing is a one-liner.
- `app.dependency_overrides.clear()`: Reset overrides after the test so they don't leak into other tests.

**Testing failure modes**:

```python
def test_fetch_timeout_returns_504(self, client):
    mock = MagicMock(spec=httpx.Client)
    mock.get.side_effect = httpx.TimeoutException("timed out")
    # side_effect makes mock.get() RAISE this exception instead of returning a value

    app.dependency_overrides[get_http_client] = lambda: mock
    # lambda: mock — returns the mock directly (no-arg function)

    resp = client.get("/external/todos")
    assert resp.status_code == 504
```

This test proves that when the external API times out, your API returns `504` instead of crashing with `500`. This is the kind of test that separates senior from mid-level — you're testing failure handling, not just happy paths.

### Coverage

```bash
pytest --cov=. --cov-report=term-missing -v
```

- `--cov=.`: Measure coverage for all Python files in the current directory.
- `--cov-report=term-missing`: Show which specific lines aren't covered in the terminal output.
- Output looks like:
  ```
  Name               Stmts   Miss  Cover   Missing
  routes.py             45      2    96%    67, 72
  external_routes.py    38      5    87%    44-48
  ```

**What to say**: "I'd enforce a coverage floor in CI — typically 80-85%. But I care more about covering critical paths (error handling, edge cases) than hitting a number. 100% coverage with no edge case tests is worse than 80% with good negative testing."

---

## 5.7 Security Awareness

### Authentication Flow (OAuth2 + JWT)

You won't implement this in most interviews, but explain it:

1. Client sends username/password to `POST /auth/token`
2. Server verifies credentials, generates a JWT (JSON Web Token)
3. JWT contains claims: `{"sub": "user_id", "role": "admin", "exp": 1700000000}`
4. Client sends JWT in `Authorization: Bearer <token>` on every request
5. Server validates the JWT signature and checks expiration

**FastAPI implementation sketch**:

```python
from fastapi.security import OAuth2PasswordBearer
from fastapi import Depends, HTTPException

oauth2_scheme = OAuth2PasswordBearer(tokenUrl="/auth/token")

def get_current_user(token: str = Depends(oauth2_scheme)):
    # Decode and validate the JWT
    # If invalid or expired, raise 401
    # Return the user object
    ...

@router.get("/tasks/")
def list_tasks(user = Depends(get_current_user)):
    # Only authenticated users reach this code
    # user.role can be checked for authorization (RBAC)
    ...
```

**Key points**:
- `OAuth2PasswordBearer` automatically reads the `Authorization: Bearer <token>` header
- `Depends(get_current_user)` makes auth a dependency — easy to add to any route
- **Authentication** (who are you?) vs **Authorization** (what can you do?) are separate concerns
- RBAC (Role-Based Access Control): "Admins can delete, editors can update, viewers can only read"

### Input Validation as Security

```python
class TaskCreate(BaseModel):
    title: str = Field(..., min_length=1, max_length=200)
```

This isn't just UX — it's security. Without `max_length`, a malicious client could send a 10GB title and crash your server (denial of service). Without `min_length`, they could create resources with empty names that break downstream logic.

Pydantic validation also prevents **mass assignment attacks**. Because each endpoint has a specific model (`TaskCreate` for POST, `TaskUpdate` for PATCH), a client can't sneak in fields like `{"title": "Hack", "is_admin": true}` — Pydantic ignores fields not in the model.

---

## 5.8 Deployment & Operations

### Health vs Readiness

```python
@app.get("/health")
def health_check():
    return {"status": "ok"}

@app.get("/ready")
def readiness_check():
    return {"status": "ready"}
```

**Two different questions**:

- **`/health` (Liveness)**: "Is the process running and able to respond?" If this fails, the orchestrator (Kubernetes) kills and restarts the container. Should be lightweight — no DB calls, no external checks. If your Python process is alive, this returns 200.
- **`/ready` (Readiness)**: "Can this instance serve real traffic?" Checks dependencies — database connection, cache connectivity, required external services. If this fails, the load balancer stops sending traffic to this instance but does NOT restart it. The instance might be starting up, or a dependency might be temporarily down.

**Why both?**: Imagine your database goes down. Health check still passes (the process is fine), but readiness fails (can't serve real requests). The load balancer routes traffic to other healthy instances while this one waits for the DB to come back. Without this distinction, the orchestrator would kill and restart your instance — which doesn't help when the DB is down.

**Production readiness check**:
```python
@app.get("/ready")
def readiness_check():
    checks = {}
    # Check database
    try:
        db.execute("SELECT 1")
        checks["database"] = "ok"
    except Exception:
        checks["database"] = "failed"
    # Check cache
    try:
        redis.ping()
        checks["cache"] = "ok"
    except Exception:
        checks["cache"] = "failed"

    all_ok = all(v == "ok" for v in checks.values())
    status_code = 200 if all_ok else 503
    return JSONResponse(content={"checks": checks}, status_code=status_code)
```

### Docker

**What to say**: "I'd containerize with a multi-stage build. First stage installs dependencies, second stage copies only what's needed into a slim image. I'd run as a non-root user for security, and pin my base image version for reproducibility."

### Process Management

**What to say**: "Uvicorn is a great ASGI server for development, but in production I'd run it behind Gunicorn as a process manager with multiple Uvicorn workers: `gunicorn main:app -w 4 -k uvicorn.workers.UvicornWorker`. The number of workers depends on CPU cores — a common starting point is `2 * cores + 1`."

### CI/CD Pipeline

Describe this flow:
1. Developer opens a PR
2. CI runs: lint (ruff/black), type checking (mypy), tests (pytest --cov), security scanning
3. All checks pass -> PR can be merged
4. Merge to main -> automated deploy to staging
5. Smoke tests pass on staging -> promote to production
6. Database migrations run before the new code deploys

**What to say**: "Tests run on every PR in CI. Deploys are automated — merge to main deploys to staging, promote to production after smoke tests. Migrations run as a pre-deploy step so the schema is ready before the new code starts."

---

# Part 6: Design Questions — Complete Interview Answers

> These are fully worked-out answers to common backend design interview questions. Each answer demonstrates the "why behind every decision" thinking expected at senior/staff level. Practice saying these out loud — the goal is to sound natural, not rehearsed.

### "How would you add auth?"

"I'd use OAuth2 with JWT tokens. The user authenticates once through a `/auth/token` endpoint, gets a JWT, and sends it as a Bearer token on subsequent requests. FastAPI has built-in support through `OAuth2PasswordBearer` and `Depends()`. I'd verify the token signature and expiration in a dependency that can be applied to any route. For authorization, I'd use role-based access control — the JWT claims include the user's role, and each endpoint checks whether that role has permission. The auth logic lives in a shared dependency, so adding it to a new route is just `user = Depends(get_current_user)`. For token refresh, I'd issue a short-lived access token (15 min) and a longer-lived refresh token (7 days), and provide a `/auth/refresh` endpoint."

### "How would you deploy this?"

"I'd Dockerize the app with a multi-stage build for a small, secure image. In production, I'd run Uvicorn behind Gunicorn with `2n+1` workers where `n` is the number of CPU cores. Nginx or a cloud load balancer sits in front for TLS termination, static file serving, and basic rate limiting. The CI/CD pipeline runs tests and linting on every PR. Merge to main auto-deploys to staging; promotion to production is gated on smoke tests. Database migrations run as a pre-deploy step using Alembic. I'd use health and readiness endpoints for zero-downtime deployments — Kubernetes or the load balancer checks `/ready` before routing traffic to a new instance."

### "How would you handle a database?"

"I'd use SQLAlchemy as the ORM with async support via `asyncpg` for PostgreSQL. The repository pattern keeps database logic separate from routes — routes call `task_repo.get_by_id(42)` instead of writing SQL inline. This makes swapping the data layer easy (which is exactly what the current in-memory implementation demonstrates). For migrations, I'd use Alembic with auto-generated migration scripts that are reviewed in PRs. Connection pooling is handled by SQLAlchemy's built-in pool — I'd tune pool size based on the number of workers. In production, I'd add read replicas for heavy read workloads and use connection pooling through PgBouncer if needed."

### "How would you scale this?"

"The app is already stateless — no session data in memory, no local file storage — so horizontal scaling is straightforward. I'd start by adding instances behind a load balancer. For the database, I'd add read replicas for read-heavy workloads and use connection pooling. For frequently accessed data that doesn't change often, I'd add Redis as a caching layer with TTL-based invalidation. For heavy or long-running operations (file processing, bulk imports), I'd offload them to an async task queue like Celery with Redis or RabbitMQ as the broker. The key architectural principle is: keep the API layer thin and stateless, push complexity to specialized services."

### "What if the external API is slow?"

"First, I'd set aggressive timeouts — don't let a slow dependency hold connections indefinitely. Then I'd implement a circuit breaker: after N consecutive failures, stop calling the external API for a cooldown period and return a cached response or a degraded result instead. For retries, I'd use exponential backoff with jitter to avoid thundering herd problems. If the external data doesn't need to be real-time, I'd cache it in Redis with a TTL and serve from cache when possible. The dependency injection pattern in the code makes all of this testable — I can swap in a caching client or a circuit breaker wrapper without changing the route logic."

### "How would you monitor this in prod?"

"Three layers: structured JSON logs shipped to a centralized system like Datadog or CloudWatch for search and alerting. Prometheus metrics exposed at `/metrics` for request count, error rate, and latency percentiles (P50, P95, P99) — I'd alert on P99 latency spikes and error rate thresholds. OpenTelemetry traces for request flow across services, especially if we go multi-service. The request ID middleware we already have is the foundation for trace correlation. I'd set up dashboards showing the RED metrics (Rate, Errors, Duration) per endpoint and alert the on-call engineer if error rate exceeds 1% or P99 exceeds 2 seconds."

### "How would you handle file uploads at scale?"

"I wouldn't store files on the API server. Instead, I'd generate presigned URLs for direct upload to S3 (or equivalent object storage). The flow is: client calls our API to get a presigned upload URL, client uploads directly to S3, S3 notifies our API (via webhook or SQS) when the upload is complete, then we process the file asynchronously via a Celery worker. This keeps the API server from being a bottleneck for large files. For the current implementation, `UploadFile` streams the file in chunks so it doesn't load the entire file into memory, but at real scale you'd still want the presigned URL pattern."

---

# Part 7: Test-Day Strategy

## Before the Test
- **Do a CodeSignal practice run.** Navigate the IDE, find the "Run" button, understand how results display. This alone saves 5-10 minutes.
- **Know which SQL dialect** the test uses (likely PostgreSQL or Spark SQL). Key differences: date functions, string functions, NULLIF availability.
- **Have these mental templates ready**: top-N per group, islands-and-gaps, running totals, sessionization, cohort analysis, YoY comparison.

## During the Test
1. **Skim all questions first** (~2 min). Tag each as easy/medium/hard.
2. **Do easy questions first** to bank points and build confidence.
3. **Read the FULL problem** before writing any code. The business context is often long, but the actual task may be simple. Look for the actual deliverable at the END of the description.
4. **Time budget**: If 90 minutes with 3 sections, roughly 25-30 min each. Don't spend >40% of total time on one question.
5. **Test incrementally**: Run after each step. Build up complex queries piece by piece.
6. **Check edge cases**: NULLs, empty groups, division by zero, date boundaries.

## Common Gotchas
- **NULL in aggregations**: `AVG` ignores NULLs, `COUNT(*)` counts all rows but `COUNT(col)` skips NULLs
- **BETWEEN is inclusive** on both ends in SQL
- **Integer division**: `5/2 = 2` in many SQL dialects. Use `5.0/2` or `CAST(5 AS DECIMAL)/2`
- **PySpark column ambiguity after joins**: always alias or drop duplicate columns
- **PySpark lazy evaluation**: nothing executes until an action (`.show()`, `.count()`, `.collect()`)
- **Pandas SettingWithCopyWarning**: use `.loc[]` for assignment, or work on explicit copies

---

# Part 8: 5-Day Prep Plan

| Day | Focus | Activities | Time |
|-----|-------|-----------|------|
| **1** | SQL Foundations | Window functions (all types), CTEs, self-joins. Solve problems S1 + S4 above. Do 8 LeetCode SQL Medium problems. | 3-4 hrs |
| **2** | SQL Advanced + PySpark Intro | Islands-and-gaps (S3), cohort (S2). Start PySpark: DataFrame basics, groupBy, joins. CodeSignal Learn PySpark path. | 4 hrs |
| **3** | PySpark Deep | Window functions in PySpark, null handling, UDFs, SQL-in-Spark. Solve P1 + P2 above. Practice in Databricks Community Edition. | 3-4 hrs |
| **4** | Python / Pandas | Data cleaning patterns (Y1), time series (Y3), funnel analysis (Y2). StrataScratch pandas problems. | 3-4 hrs |
| **5** | Full Mock + Review | Timed 90-min mock mixing all 3 areas. Review weak areas. Familiarize with CodeSignal IDE. Rest well. | 2-3 hrs |

## Backend Engineering Practice Drill (Supplemental)

If your interview includes backend/system design components beyond the CodeSignal assessment, use this 5-day drill to prepare the FastAPI and design question material from Parts 5-6:

| Day | Focus | Activities | Time |
|-----|-------|-----------|------|
| **1** | Read & Internalize | Read Part 5 (Backend Engineering) end to end. Run any practice project code. Read every log line. | 2 hrs |
| **2** | Rebuild from Memory | Delete the backend practice code and rebuild from memory. Time yourself. | 2-3 hrs |
| **3** | Timed Drills | Do 2 drills under time pressure (30-45 min each). Practice explaining your decisions out loud. | 1.5-2 hrs |
| **4** | Full Mock | Build the entire backend project from scratch in 90 min while narrating your decisions to an imaginary interviewer. | 1.5 hrs |
| **5** | Review | Review the design question answers in Part 6. Practice saying them out loud. Get a good night's sleep. | 1 hr |

> The single biggest differentiator at senior/staff level: **you explain why, not just how**. Every design choice should come with a tradeoff you can articulate.

## Key Resources
- **LeetCode SQL 50** -- free, great for pattern practice
- **CodeSignal Learn: Introduction to PySpark** -- directly on the assessment platform
- **Databricks Community Edition** -- free PySpark notebooks
- **StrataScratch** -- real interview questions from tech companies
- **HackerRank SQL** -- timed practice environment
- **FastAPI Documentation** -- official docs for API design patterns
- **pytest Documentation** -- fixtures, mocking, and test organization
