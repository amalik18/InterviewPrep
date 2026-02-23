# Databricks Solutions Architect — Senior/Staff Interview Study Guide

---

## Table of Contents

- [Section 0: Interview Process & What to Expect](#section-0-interview-process--what-to-expect)
  - [0.1 Role Overview — Senior SA, Enterprise](#01-role-overview--senior-sa-enterprise)
  - [0.2 Typical SA Interview Flow](#02-typical-sa-interview-flow)
  - [0.3 Interview Expectations (Senior SA)](#03-interview-expectations-senior-sa)
- [Section 1: Databricks Platform — Deep Technical Knowledge](#section-1-databricks-platform--deep-technical-knowledge)
  - [1.1 Lakehouse Architecture (Foundational)](#11-lakehouse-architecture-foundational)
  - [1.2 Delta Lake (Must Know Cold)](#12-delta-lake-must-know-cold)
  - [1.3 Unity Catalog (Governance — High Priority)](#13-unity-catalog-governance--high-priority)
  - [1.4 Compute: Spark, Photon, SQL Warehouses](#14-compute-spark-photon-sql-warehouses)
  - [1.5 Data Engineering: Lakeflow & Delta Live Tables (DLT)](#15-data-engineering-lakeflow--delta-live-tables-dlt)
  - [1.6 AI/ML: Mosaic AI & MLflow](#16-aiml-mosaic-ai--mlflow)
  - [1.7 Competitive Landscape (Critical for SA Role)](#17-competitive-landscape-critical-for-sa-role)
  - [1.8 Vertical Use Cases (Energy, Healthcare, Manufacturing)](#18-vertical-use-cases-energy-healthcare-manufacturing)
- [Section 2: System Design for SA Interviews](#section-2-system-design-for-sa-interviews)
  - [2.1 Framework for Data Architecture Design](#21-framework-for-data-architecture-design)
  - [2.2 Practice Design Scenarios](#22-practice-design-scenarios)
- [Section 3: Spark Performance Tuning (Staff-Level Depth)](#section-3-spark-performance-tuning-staff-level-depth)
  - [3.1 The Five Causes of Slow Spark Jobs](#31-the-five-causes-of-slow-spark-jobs)
  - [3.2 Key Spark Configurations to Know](#32-key-spark-configurations-to-know)
- [Section 4: Behavioral & Presentation Prep](#section-4-behavioral--presentation-prep)
  - [4.1 STAR Stories (Prepare 6-8)](#41-star-stories-prepare-6-8)
  - [4.2 Presentation / Demo Round](#42-presentation--demo-round)
- [Section 5: Value Selling & Business Acumen](#section-5-value-selling--business-acumen)
  - [5.1 TCO (Total Cost of Ownership) Arguments](#51-tco-total-cost-of-ownership-arguments)
  - [5.2 Champion Building Strategy](#52-champion-building-strategy)
- [Section 6: Coding Prep](#section-6-coding-prep)
  - [6.1 Spark Coding Patterns](#61-spark-coding-patterns)
  - [6.2 SQL Patterns to Know](#62-sql-patterns-to-know)
  - [6.3 Live Coding / Vibe Coding (SA Demo Sessions)](#63-live-coding--vibe-coding-sa-demo-sessions)
- [Section 7: Study Plan & Reading List](#section-7-study-plan--reading-list)
  - [7.1 2-Week Intensive Plan](#71-2-week-intensive-plan)
  - [7.2 4-Week Deep Study Plan (Senior SA)](#72-4-week-deep-study-plan-senior-sa)
  - [7.3 Essential Reading List](#73-essential-reading-list)
  - [7.4 Hands-On Practice](#74-hands-on-practice)

---

# SECTION 0: INTERVIEW PROCESS & WHAT TO EXPECT

## 0.1 Role Overview — Senior SA, Enterprise

| Attribute | Detail |
|-----------|--------|
| **Team** | Field Engineering (pre-sales) |
| **Territory** | Large enterprise accounts ($1M+ ARR) |
| **What you do** | Technical strategy, POCs, demos, champion-building for Databricks' largest customers |
| **Focus** | Value selling, data-driven business transformation, ML & AI use cases across verticals (energy, healthcare, manufacturing) |
| **Languages** | Python, R, Scala, or Java (live coding sessions with stakeholders) |
| **Pay range** | $219K-$301K OTE (base + commission) |

### What This Role Actually Does Day-to-Day
You are the senior technical voice for Databricks' most important accounts. You partner with AEs (sales reps) to develop technical strategy that leads to $1M+ deals. Monday you're whiteboarding a lakehouse migration for an energy company. Wednesday you're building a POC showing real-time pipeline monitoring. Friday you're presenting to a CTO on how Databricks replaces their Hadoop/Snowflake stack. You also mentor junior SAs and build movements of technical champions within accounts.

### Platform Fluency — What You Must Explain to Any Audience

| Component | What | Business Value Pitch |
|-----------|------|---------------------|
| **Lakehouse** | Unified data lake + warehouse | "One platform instead of three. Lower cost, no data copies, faster time-to-insight." |
| **Delta Lake** | ACID transactions on data lake | "Your data lake becomes as reliable as a warehouse -- no more data swamp." |
| **Unity Catalog** | Unified governance | "One security model for all your data AND AI. Audit everything. Share safely." |
| **Photon** | Fast query engine | "Your SQL queries run 2-12x faster. Same code, just faster." |
| **DLT / Lakeflow** | Managed ETL | "Your engineers write the logic, we handle the plumbing -- retries, scaling, quality checks." |
| **Databricks SQL** | Serverless SQL warehouse | "Your analysts use their favorite BI tools. It just works, and it auto-scales." |
| **Mosaic AI** | GenAI platform | "Build AI applications on YOUR data, governed by YOUR security policies." |
| **Delta Sharing** | Zero-copy data sharing | "Share data with partners without copying it. They don't need Databricks." |

---

## 0.2 Typical SA Interview Flow (3-6 weeks total)

| Round | Format | Duration | Focus |
|-------|--------|----------|-------|
| **1. Recruiter Screen** | Phone/Video | 30 min | Background, why Databricks, role fit |
| **2. Hiring Manager** | Video | 45-60 min | Experience deep-dive, leadership, motivation |
| **3. Technical Assignment** | Take-home | 48-72 hrs | Hands-on Spark/SQL/architecture task (expect ~3-5 hrs of work) |
| **4. Technical Interview(s)** | Video | 1-2 x 60 min | Describe architectures you've built, Spark optimization, ETL, data engineering depth |
| **5. Sales/Demo Presentation** | Video to panel | 45-60 min | Present a Databricks-based solution to a simulated customer; handle objections |
| **6. Behavioral / Cross-functional** | Video | 45-60 min | STAR-format stories, collaboration, customer empathy |
| **7. Final Panel / VP Review** | Video | 30-60 min | Values alignment, strategic thinking |

**Key insight from candidate reports:** The SA role at Databricks sits at the intersection of pre-sales and deep engineering. The technical rounds test whether you can *describe a real architecture you've built*, explain the business problem it solved, identify areas for improvement, and answer deep questions about Spark, ETL, and data engineering. The presentation round extends this by simulating a customer engagement -- you'll propose a Databricks-based solution and face objections like "We already have Snowflake, why switch?"

---

## 0.3 Interview Expectations (Senior SA)

| Round | Focus |
|-------|-------|
| **Recruiter** | Background, deal experience, territory fit |
| **Hiring Manager** | Enterprise account experience, technical strategy, mentorship ability |
| **Technical Assignment** | Take-home: Build a POC or solve a technical challenge (~3-5 hrs) |
| **Technical Interview** | Describe architectures you've built, business problems solved, Spark/ETL/data engineering depth. Live/vibe coding session. |
| **Customer Demo / Presentation** | Present Databricks solution to simulated customer (CTO + data lead). Handle objections. Show business acumen. |
| **Behavioral / Values** | Leadership, influence, mentorship, customer obsession |

---

# SECTION 1: DATABRICKS PLATFORM — DEEP TECHNICAL KNOWLEDGE

This is the single most important section. You must know the platform as if you've been selling and implementing it for years. Every interviewer will test this.

## 1.1 Lakehouse Architecture (Foundational)

### The Problem Databricks Solves
Traditional architectures force a choice: data lakes (cheap, scalable, but unreliable) or data warehouses (reliable, fast queries, but expensive and siloed). Most enterprises end up with both, creating:
- Data duplication and staleness
- ETL hell (moving data lake to warehouse)
- Governance gaps (two systems = two security models)
- Inability to run ML on warehouse data or BI on lake data

### The Lakehouse Answer
A single architecture combining the best of both:
- **Storage**: Open file formats (Delta Lake / Apache Iceberg) on cloud object stores (S3, ADLS, GCS) -- cheap, scalable, you own your data
- **Compute**: Decoupled, serverless, auto-scaling (Spark, Photon, SQL Warehouses)
- **Governance**: Single catalog (Unity Catalog) for ALL assets -- tables, models, files, notebooks
- **Workloads**: DE, DS, ML, BI, AI all on the same data -- no copies

### Medallion Architecture (Bronze -> Silver -> Gold)
```
Raw Sources                                     Business Users
    |                                                ^
    v                                                |
+---------+     +----------+     +----------+   +--------+
| BRONZE   |---->| SILVER    |---->|  GOLD    |-->| BI/ML  |
| Raw/     |     | Cleaned/  |     | Business |   | Apps   |
| Ingested |     | Conformed |     | Aggregated|   |        |
+---------+     +----------+     +----------+   +--------+
  Append-only    Deduped,         Aggregated,     Dashboards,
  Schema on      validated,       domain-specific  ML models,
  read           typed            KPIs             AI agents
```

**Be ready to explain:**
- Why three layers? (Isolation of concerns, reprocessability, different SLAs)
- When do you deviate? (Sometimes 2 layers is enough; sometimes you need a "platinum" layer for ML feature stores)
- How does each layer handle schema evolution differently?

---

## 1.2 Delta Lake (MUST KNOW COLD)

Delta Lake is the storage layer that makes the lakehouse possible. It's the most technically tested topic for SA interviews.

### What It Is
An open-source storage framework that adds reliability to data lakes:
- **ACID transactions** on cloud object stores
- **Transaction log** (`_delta_log/`) -- ordered JSON files tracking every change
- **Parquet files** underneath -- columnar, compressed, splittable

### How the Transaction Log Works
```
my_table/
+-- _delta_log/
|   +-- 00000000000000000000.json    <- initial table creation
|   +-- 00000000000000000001.json    <- first write
|   +-- 00000000000000000002.json    <- second write
|   +-- 00000000000000000010.checkpoint.parquet  <- checkpoint every 10 commits
+-- part-00000-xxxx.parquet
+-- part-00001-xxxx.parquet
+-- ...
```

Each JSON log entry contains **actions**:
- `add` -- new files added
- `remove` -- files logically deleted (tombstoned)
- `metaData` -- schema changes
- `commitInfo` -- who/when/what
- `protocol` -- minimum reader/writer versions

**Optimistic Concurrency Control:**
1. Writer reads latest table version
2. Writer prepares changes locally
3. Writer attempts to commit (write new log entry)
4. If another writer committed in between -> conflict detection -> retry or fail
5. No locks needed -- just atomic file creation in cloud storage

### Key Delta Lake Features (Know These Deeply)

**Time Travel:**
```sql
-- Query table as of version 5
SELECT * FROM my_table VERSION AS OF 5;

-- Query table as of a timestamp
SELECT * FROM my_table TIMESTAMP AS OF '2024-01-15 10:00:00';

-- Restore table to previous version
RESTORE TABLE my_table TO VERSION AS OF 5;
```
- Use cases: auditing, debugging, regulatory compliance, reproducible ML
- Retention controlled by `delta.logRetentionDuration` (default 30 days) and `delta.deletedFileRetentionDuration` (default 7 days)

**Schema Enforcement & Evolution:**
```sql
-- Schema enforcement: writes with wrong schema are rejected
-- Schema evolution: automatically add new columns
SET spark.databricks.delta.schema.autoMerge.enabled = true;

-- Or per-write:
df.write.format("delta").option("mergeSchema", "true").mode("append").save(path)
```

**MERGE (Upsert):**
```sql
MERGE INTO target AS t
USING source AS s
ON t.id = s.id
WHEN MATCHED AND s.updated_at > t.updated_at THEN UPDATE SET *
WHEN NOT MATCHED THEN INSERT *
WHEN NOT MATCHED BY SOURCE THEN DELETE;
```
- Critical for CDC (Change Data Capture) pipelines
- Be ready to explain MERGE performance tuning (partition pruning, Z-ORDER on join keys)

**Optimization Commands:**
```sql
-- Compact small files (bin-packing)
OPTIMIZE my_table;

-- Z-ORDER: co-locate related data for faster filtering
OPTIMIZE my_table ZORDER BY (customer_id, date);

-- VACUUM: physically delete tombstoned files
VACUUM my_table RETAIN 168 HOURS;
```

**Liquid Clustering (newer, replacing Z-ORDER + partitioning):**
```sql
CREATE TABLE my_table (...) CLUSTER BY (region, date);
-- Automatically reorganizes data as it's written -- no manual OPTIMIZE needed
```

**Change Data Feed (CDF):**
```sql
-- Enable CDF on a table
ALTER TABLE my_table SET TBLPROPERTIES (delta.enableChangeDataFeed = true);

-- Read changes since version 5
SELECT * FROM table_changes('my_table', 5);
-- Returns: _change_type (insert, update_preimage, update_postimage, delete)
```

---

## 1.3 Unity Catalog (Governance — HIGH PRIORITY)

Unity Catalog is Databricks' answer to governance. As of Dec 2025, new accounts ONLY use Unity Catalog (legacy Hive metastore is deprecated). Know this deeply.

### Three-Level Namespace
```
Metastore (account-level)
  +-- Catalog (e.g., "prod", "dev", "marketing")
       +-- Schema (e.g., "sales", "raw", "features")
            +-- Table / View / Function / Model / Volume
```

### What Unity Catalog Governs
- Delta Lake tables and Apache Iceberg tables
- Views (including materialized views)
- ML models (MLflow model registry)
- Volumes (unstructured files -- images, PDFs, etc.)
- Functions (UDFs)
- Connections (external databases via Lakehouse Federation)
- AI assets (Vector search indexes, serving endpoints)

### Key Features
- **Fine-grained access control**: Table, row, and column-level security
- **Attribute-based access control (ABAC)**: Tag-driven policies across catalogs
- **Lineage**: Automatic column-level lineage tracking across notebooks, jobs, and dashboards
- **Data sharing**: Delta Sharing (open protocol) -- share data without copying, even to non-Databricks consumers
- **Audit logging**: Every data access event logged for compliance
- **Metrics**: Define business metrics as first-class catalog objects (new in 2025)

### Delta Sharing
- Open protocol (recipient doesn't need Databricks)
- Zero-copy -- data stays in provider's storage
- Supports sharing to Iceberg clients (Snowflake, Trino, Flink)
- Built-in recipient management, audit trails, token expiration

**Interview angle:** Be ready to explain how Unity Catalog replaces fragmented governance (separate IAM, Hive metastore, Ranger, etc.) with a single pane.

---

## 1.4 Compute: Spark, Photon, SQL Warehouses

### Apache Spark Architecture (Know This at Staff Level)
```
Driver ------------------------------------------
  |  SparkContext / SparkSession
  |  DAG Scheduler -> stages (shuffle boundaries)
  |  Task Scheduler -> tasks (one per partition)
  |
  +-- Executor 1 -- [Task] [Task] [Task]
  +-- Executor 2 -- [Task] [Task] [Task]
  +-- Executor N -- [Task] [Task] [Task]
       |
       +-- Each executor has: cores, memory (execution + storage)
```

**Catalyst Optimizer Pipeline:**
1. **Parsing** -> Abstract Syntax Tree (AST)
2. **Analysis** -> resolve column names, types using catalog
3. **Logical Optimization** -> predicate pushdown, constant folding, column pruning
4. **Physical Planning** -> choose join strategies (broadcast vs sort-merge vs shuffle-hash)
5. **Code Generation** (Tungsten / Photon) -> compile to JVM bytecode or native code

**Adaptive Query Execution (AQE):**
- Dynamically adjusts query plans at runtime based on actual data statistics
- Auto-coalesces shuffle partitions (reduces small-file problems)
- Converts sort-merge joins to broadcast joins if one side is small
- Optimizes skewed joins by splitting large partitions

### Photon Engine
- Vectorized query engine written in C++
- Runs inside Databricks Runtime (not open source)
- 2-12x faster than standard Spark for SQL and DataFrame workloads
- Best for: scans, filters, aggregations, joins, Delta MERGE
- NOT for: UDFs (Python/Scala), ML training, RDD operations

### SQL Warehouses
- Serverless compute for BI and SQL workloads
- Auto-scales and auto-suspends
- Instant elastic compute (sub-second startup)
- Query federation: query external databases (PostgreSQL, MySQL, SQL Server) without moving data

### Additional Compute Concepts (Tier 2)
- Serverless compute vs classic clusters (cost implications)
- Predictive optimization (auto-OPTIMIZE, auto-VACUUM)
- Lakehouse Federation (query external databases without moving data)
- Lakebase (managed Postgres for data apps)

---

## 1.5 Data Engineering: Lakeflow & Delta Live Tables (DLT)

### Lakeflow (Unified Data Engineering)
As of 2025, Databricks consolidated its DE features under "Lakeflow":
- **Lakeflow Connect**: Managed connectors for ingesting from SaaS/databases (Salesforce, SAP, MySQL, etc.)
- **Lakeflow Declarative Pipelines** (formerly Delta Live Tables / DLT): Declarative ETL framework
- **Jobs & Pipelines**: Unified orchestration

### Delta Live Tables / Declarative Pipelines
```python
# Python DLT example
import dlt
from pyspark.sql.functions import *

@dlt.table(comment="Raw clickstream data")
def bronze_clicks():
    return spark.readStream.format("cloudFiles") \
        .option("cloudFiles.format", "json") \
        .load("/raw/clicks/")

@dlt.table(comment="Cleaned clicks with valid user_ids")
@dlt.expect_or_drop("valid_user", "user_id IS NOT NULL")
def silver_clicks():
    return dlt.read_stream("bronze_clicks") \
        .withColumn("event_date", to_date("timestamp")) \
        .dropDuplicates(["event_id"])

@dlt.table(comment="Daily click aggregations")
def gold_daily_clicks():
    return dlt.read("silver_clicks") \
        .groupBy("event_date", "page") \
        .agg(count("*").alias("total_clicks"),
             countDistinct("user_id").alias("unique_users"))
```

**Key DLT concepts:**
- **Expectations**: Data quality rules (`@dlt.expect`, `@dlt.expect_or_drop`, `@dlt.expect_or_fail`)
- **Streaming tables** vs **materialized views**: Streaming tables are append-only (good for CDC/logs); materialized views are recomputed (good for aggregations)
- **Auto Loader** (`cloudFiles`): Incrementally processes new files in cloud storage -- file notification mode (efficient) or directory listing mode (simple)
- **Automatic dependency resolution**: DLT infers pipeline DAG from `dlt.read()` calls
- **Recovery semantics**: Automatic retry, idempotent processing, checkpoint management

---

## 1.6 AI/ML: Mosaic AI & MLflow

### MLflow (Open-Source ML Lifecycle)
- **Tracking**: Log parameters, metrics, artifacts from experiments
- **Models**: Package models with dependencies, register in Unity Catalog
- **Model Serving**: Deploy models as REST endpoints (serverless)
- **Evaluate**: Automated evaluation for LLMs and traditional ML

### Mosaic AI
- **Model Training**: Fine-tune LLMs on your data (serverless)
- **Vector Search**: Managed vector database for RAG (retrieval-augmented generation)
- **AI Gateway**: Unified API to route to multiple LLM providers with rate limiting, logging, guardrails
- **Agent Framework**: Build tool-calling AI agents with access to Unity Catalog data
- **Foundation Model APIs**: Access hosted models (DBRX, Llama, Claude, etc.) via pay-per-token

**Interview angle:** Be able to articulate the end-to-end GenAI workflow:
1. Prepare data (Delta tables) -> 2. Chunk & embed -> 3. Store in Vector Search -> 4. Build retrieval chain -> 5. Deploy as agent with tool access -> 6. Monitor with MLflow -> 7. Govern with Unity Catalog

---

## 1.7 Competitive Landscape (CRITICAL for SA Role)

You WILL be asked "Why Databricks over X?" -- likely during the presentation round.

### Databricks vs Snowflake

| Dimension | Databricks | Snowflake |
|-----------|-----------|-----------|
| **Architecture** | Open lakehouse (you own storage) | Closed, proprietary storage |
| **Data formats** | Delta Lake + Iceberg (open) | Proprietary (FDN format) |
| **Compute** | Spark + Photon + SQL Warehouses | Virtual warehouses (SQL-focused) |
| **ML/AI** | Native (MLflow, Mosaic AI, fine-tuning) | Cortex (limited, newer) |
| **Streaming** | Structured Streaming, Auto Loader | Snowpipe (batch micro-batches) |
| **Governance** | Unity Catalog (data + AI unified) | Horizon (data-only, no AI assets) |
| **Lock-in** | Low (open formats, open source) | High (proprietary storage) |
| **BI** | Databricks SQL + Genie (AI-powered BI) | Snowsight + Streamlit |
| **Pricing** | DBU-based, serverless options | Credit-based, warehouse-time |

**Key talking points:**
- "Snowflake is excellent for SQL analytics and data warehousing. Databricks extends beyond BI into the full data + AI lifecycle -- same governance, same data, no copies."
- "With open formats (Delta, Iceberg), customers avoid vendor lock-in. Their data works with any engine."
- "For ML-heavy orgs, Databricks is the only platform where you can train, fine-tune, deploy, and monitor models on the same platform where the data lives."

#### Snowflake Objection-Handling Framework (for $1M+ Deals)

```
Customer: "We already use Snowflake for our analytics. Why do we need Databricks?"

Your framework:
1. ACKNOWLEDGE: "Snowflake is an excellent SQL analytics platform. Many of
   our customers started there and found they needed more."

2. DIFFERENTIATE on use cases Snowflake can't match:
   - ML/AI: "Can your data scientists train models in Snowflake?
     With Databricks, they work on the same data, same governance."
   - Streaming: "Do you have real-time data needs? Structured Streaming
     gives you sub-minute latency. Snowpipe is micro-batch at best."
   - Unstructured data: "Images, PDFs, sensor data -- Databricks handles
     it natively. Snowflake doesn't."
   - Open formats: "With Delta Lake and Iceberg, you OWN your data.
     No vendor lock-in. Your data works with any engine."
   - GenAI: "Build RAG pipelines, fine-tune models, deploy agents --
     all governed by Unity Catalog. Snowflake Cortex is years behind."

3. LAND AND EXPAND: "We don't need to replace Snowflake. Start with
   one use case where Databricks excels -- ML, streaming, or GenAI.
   Prove value, then expand."
```

### Databricks vs Cloud-Native (BigQuery, Redshift, Synapse)
- These are warehouse-first, tied to a single cloud
- Databricks is multi-cloud (AWS, Azure, GCP) with the SAME API and features
- Open format means no migration pain if switching clouds
- Multi-cloud: "You're on AWS today, but what about Azure tomorrow? Databricks works the same everywhere."
- Open: "BigQuery is proprietary. Delta Lake and Iceberg are open standards."
- Unified: "Synapse has separate services for everything. Databricks is one platform."

### Databricks vs dbt + Snowflake / dbt + BigQuery
- DLT/Lakeflow is Databricks' answer to dbt -- declarative transformations with built-in quality monitoring
- dbt works great for SQL transformations but doesn't handle streaming, ML, or unstructured data
- Databricks supports dbt as well (not mutually exclusive)

### Databricks vs Hadoop/On-Prem
- "Spark is the successor to MapReduce. Databricks is managed Spark + so much more."
- Migration path: Lift-and-shift Spark jobs -> modernize to Delta Lake -> add governance with Unity Catalog
- Key selling point for legacy modernization accounts

---

## 1.8 Vertical Use Cases (Energy, Healthcare, Manufacturing)

Enterprise SA deals often require industry-specific knowledge. Prepare these vertical narratives with Databricks-specific architecture mapped to each.

### Energy (Oil & Gas)
- Real-time pipeline monitoring (IoT sensor data -> Structured Streaming -> anomaly detection)
- Predictive maintenance on drilling equipment
- Energy trading optimization (price forecasting, risk modeling)
- Environmental compliance reporting (audit-ready data with Unity Catalog)
- Reservoir modeling (ML on seismic data)

### Healthcare
- Patient readmission prediction
- Claims fraud detection
- Clinical trial data management (HIPAA-compliant with Unity Catalog)
- Medical imaging analysis (unstructured data in Volumes)
- Drug interaction analysis

### Manufacturing
- Supply chain optimization
- Quality defect prediction (sensor data -> ML)
- Digital twin simulation
- Demand forecasting
- Equipment maintenance scheduling

---

# SECTION 2: SYSTEM DESIGN FOR SA INTERVIEWS

## 2.1 Framework for Data Architecture Design

Use this structure for both the technical interview and the demo presentation:

### Step 1: Clarify Requirements
- What data sources? (Databases, APIs, SaaS, streaming, files)
- What latency requirements? (Real-time, near-real-time, batch)
- What consumers? (BI dashboards, ML models, operational apps, external partners)
- What scale? (GB/day? TB/day? Row counts?)
- What compliance? (PII, GDPR, HIPAA, SOX)

### Step 2: Architecture Diagram
```
Data Sources              Ingestion              Lakehouse               Consumption
-------------           ----------            -------------           --------------
Postgres (CDC)  ---->  Lakeflow Connect  -->  Bronze (raw)   ---->    Databricks SQL
Kafka streams   ---->  Auto Loader       -->  Silver (clean)  ---->    ML/AI (MLflow)
S3 files        ---->  Structured Stream  -->  Gold (agg)     ---->    BI (Power BI)
Salesforce API  ---->  REST + Notebooks   -->  Feature Store   ---->    Delta Sharing
                                                    |
                                              Unity Catalog
                                          (governance + lineage)
```

### Step 3: Storage Design
- **Partitioning strategy**: By date? By region? Use liquid clustering instead?
- **File format**: Delta (default) or managed Iceberg (for Snowflake interop)?
- **Retention**: Time travel + VACUUM policies
- **Compaction**: OPTIMIZE frequency, Z-ORDER columns

### Step 4: Compute Design
- **Ingestion**: Streaming cluster (always-on) vs triggered batch jobs
- **Transformation**: DLT pipeline with expectations
- **Serving**: Serverless SQL Warehouse for BI, model serving endpoints for AI

### Step 5: Governance & Security
- Unity Catalog structure (catalogs for dev/staging/prod)
- Row/column-level security for PII
- Data masking policies
- Lineage for audit and impact analysis

### Step 6: Cost & Ops
- Autoscaling policies
- Job scheduling and alerting
- Monitoring (Ganglia, Spark UI, DLT event logs)
- FinOps: DBU budgets, cluster policies

---

## 2.2 Practice Design Scenarios

### Scenario A: Real-Time Fraud Detection (Financial Services)
**Prompt:** "A large bank wants to detect fraudulent transactions in real-time. They have 50M transactions/day across credit cards and wire transfers. They need sub-second decisions and a dashboard for fraud analysts."

**Your answer should cover:**
- **Ingestion**: Kafka -> Structured Streaming -> Bronze Delta table (append-only)
- **Feature engineering**: Silver layer with enriched features (rolling averages, velocity checks, merchant risk scores) using windowed aggregations in Spark Structured Streaming
- **ML model**: Trained offline on historical fraud data, registered in MLflow, served via Model Serving endpoint
- **Scoring**: Stream hits model endpoint for real-time scoring -> results written to Gold table + sent to downstream alert system
- **Analyst dashboard**: Databricks SQL + BI dashboards on Gold layer
- **Governance**: PII masking on card numbers, row-level security per analyst region, full lineage for regulatory audit

### Scenario B: Customer 360 / Data Platform Modernization (Retail)
**Prompt:** "A retailer has data scattered across Salesforce, Shopify, Google Analytics, a PostgreSQL operational DB, and Excel files from marketing. They want a unified customer view for analytics and personalization."

**Your answer should cover:**
- **Ingestion**: Lakeflow Connect for SaaS sources, CDC (Debezium/Airbyte) for Postgres, Auto Loader for file drops
- **Bronze**: Raw tables per source, schema-on-read
- **Silver**: Deduplicated, standardized customer entities (MERGE for CDC), identity resolution
- **Gold**: Customer 360 table joining all attributes, segmentation, lifetime value
- **ML**: Churn prediction model, recommendation engine
- **Sharing**: Marketing team gets governed access via Delta Sharing; external agency gets anonymized subset
- **Why not Snowflake?**: ML training, streaming CDC, unstructured data (product images) all stay on-platform

### Scenario C: IoT Predictive Maintenance (Manufacturing)
**Prompt:** "A factory has 10,000 sensors sending telemetry every second. They want to predict equipment failures 24 hours in advance."

**Your answer should cover:**
- **Ingestion**: IoT Hub / Kinesis -> Structured Streaming -> Bronze (partitioned by sensor_id + date)
- **Feature engineering**: Rolling statistics (mean, std, min, max over 1h/6h/24h windows)
- **Storage**: Liquid clustering on sensor_id for efficient point lookups
- **ML**: Time-series anomaly detection model trained in MLflow, deployed for batch scoring every hour
- **Alerting**: Gold table with predicted failures -> triggers workflow -> alerts maintenance team
- **Scale**: Photon-accelerated aggregations; auto-scaling clusters for burst processing

---

# SECTION 3: SPARK PERFORMANCE TUNING (Staff-Level Depth)

You'll be asked: "Tell me about a time you optimized a Spark job" or "How have you achieved a significant performance improvement?"

## 3.1 The Five Causes of Slow Spark Jobs

### 1. Data Skew
**Symptom:** One task takes 10x longer than others.
**Diagnosis:** Spark UI -> Stages tab -> look for outlier task durations.
**Solutions:**
- **Salting**: Add random prefix to skewed key, join on salted key, then aggregate
```python
# Salt the large side
df_large = df_large.withColumn("salt", F.concat(F.col("join_key"), F.lit("_"), (F.rand() * 10).cast("int")))
# Explode the small side to match all salts
df_small_salted = df_small.crossJoin(spark.range(10).withColumnRenamed("id", "salt_id")) \
    .withColumn("salt", F.concat(F.col("join_key"), F.lit("_"), F.col("salt_id")))
```
- **AQE skew join optimization** (enable by default in Databricks Runtime)
- **Broadcast join** if small side fits in memory

### 2. Excessive Shuffling
**Symptom:** Long "Exchange" stages, high shuffle read/write bytes.
**Solutions:**
- Broadcast small tables: `spark.sql.autoBroadcastJoinThreshold` (default 10MB, increase for small dimension tables)
- Reduce shuffle partitions: `spark.sql.shuffle.partitions` (default 200 -- tune to data size)
- Use `coalesce()` instead of `repartition()` when reducing partitions
- Pre-partition data on join keys (Z-ORDER or liquid clustering)

### 3. Small File Problem
**Symptom:** Thousands of tiny files (~KB), slow reads, high list operations.
**Causes:** Frequent streaming writes, over-partitioned tables, poorly tuned jobs.
**Solutions:**
- `OPTIMIZE` (bin-packing into ~1GB files)
- Auto-compaction (`delta.autoOptimize.optimizeWrite = true`)
- Predictive optimization (Databricks auto-runs OPTIMIZE and VACUUM)
- Reduce partition columns

### 4. Spill to Disk
**Symptom:** "Spill" in Spark UI, slow tasks.
**Cause:** Insufficient executor memory for operations (aggregations, joins, sorts).
**Solutions:**
- Increase `spark.executor.memory`
- Reduce partition sizes (increase `shuffle.partitions`)
- Filter early (push predicates before joins)
- Use Photon (more memory-efficient)

### 5. Inefficient Joins
**Solutions by join type:**
- **Broadcast Hash Join**: Best when one side < broadcast threshold. O(n) scan.
- **Sort-Merge Join**: Default for large-large joins. Both sides sorted on join key.
- **Shuffle Hash Join**: When one side is somewhat smaller (but too big for broadcast).
- **Bucket Join**: Pre-bucket tables on join key -> eliminates shuffle entirely at join time.

## 3.2 Key Spark Configurations to Know

| Config | Default | Tuning |
|--------|---------|--------|
| `spark.sql.shuffle.partitions` | 200 | Set to 2-4x number of cores; AQE auto-coalesces |
| `spark.sql.autoBroadcastJoinThreshold` | 10MB | Increase to 100-256MB for dimension tables |
| `spark.sql.adaptive.enabled` | true (DBR) | Always on in Databricks |
| `spark.executor.memory` | varies | 4-8GB per core typical |
| `spark.sql.files.maxPartitionBytes` | 128MB | Increase for large scans |
| `delta.autoOptimize.optimizeWrite` | false | Set true for streaming sinks |
| `delta.autoOptimize.autoCompact` | false | Set true for append-heavy tables |

---

# SECTION 4: BEHAVIORAL & PRESENTATION PREP

## 4.1 STAR Stories (Prepare 6-8)

For a senior/staff SA role, prepare stories that demonstrate:

1. **Technical depth**: "Tell me about the most complex data architecture you've designed."
   - Cover: Scale, trade-offs, why you chose specific technologies, what you'd do differently

2. **Customer-facing impact**: "Describe a time you turned a technical solution into business value."
   - Cover: Customer's pain, your solution, quantified impact ($, time, scale)

3. **Objection handling**: "Tell me about a time a customer pushed back on your recommendation."
   - Cover: Their concern, how you validated it, how you adjusted (or stood firm with evidence)

4. **Failure / learning**: "Describe a project that didn't go as planned."
   - Cover: Root cause, your accountability, what you learned, what changed after

5. **Influence without authority**: "How did you drive adoption of a new technology across teams?"
   - Cover: Stakeholder mapping, proof of concept, measurable wins, scaling the approach

6. **Cross-functional collaboration**: "How do you work with sales, product, and engineering?"
   - Cover: Aligning incentives, translating between technical and business language

## 4.2 Presentation / Demo Round

This is often the make-or-break round for SA candidates. Based on candidate reports:

### Format
- You'll be given a **fictional customer scenario** (industry, pain points, current stack)
- You prepare a **25-35 minute presentation** proposing a Databricks-based solution
- Followed by **15-25 minutes of Q&A / objection handling**
- Audience: 2-4 interviewers playing customer roles (CTO, data lead, analyst)

### How to Structure Your Presentation
1. **Recap the customer's challenge** (2 min) -- show you listened / read the brief
2. **Current state architecture** (3 min) -- draw their existing stack, identify pain points
3. **Proposed Databricks architecture** (10 min) -- lakehouse design, end-to-end data flow
4. **Deep-dive on 1-2 key capabilities** (8 min) -- Delta Lake for reliability, Unity Catalog for governance, DLT for pipeline automation -- pick what's most relevant
5. **Business impact** (3 min) -- TCO reduction, time-to-insight improvement, risk reduction
6. **Implementation roadmap** (3 min) -- phased approach, quick wins first
7. **Q&A / objection handling** (15+ min)

### Common Objections to Prepare For
- "We already use Snowflake / BigQuery for analytics -- why add Databricks?"
- "Isn't Spark hard to manage? We don't have Spark engineers."
- "What about lock-in? How is Databricks more open than the alternatives?"
- "We tried a data lake before and it became a data swamp."
- "Our ML team uses SageMaker -- why would they switch?"
- "How does pricing work? How do we predict costs?"

### Pro Tips
- Use **architecture diagrams** -- draw the current state AND proposed state
- **Name specific Databricks features** (Unity Catalog, DLT expectations, Auto Loader, Photon, liquid clustering) -- this shows platform fluency
- **Connect every technical point to a business outcome** ("DLT expectations ensure data quality, which means your finance team can trust the reports without manual reconciliation")
- Be honest about trade-offs ("For pure SQL analytics, Snowflake is excellent -- Databricks shines when you need ML, streaming, and analytics on the same data")

---

# SECTION 5: VALUE SELLING & BUSINESS ACUMEN

This section covers the commercial and strategic skills that separate a Senior SA from a mid-level technical resource. Enterprise deals at $1M+ ARR require you to speak the language of business outcomes, not just features.

## 5.1 TCO (Total Cost of Ownership) Arguments

```
"Let me quantify the value for your organization:

Current state costs:
- Snowflake: $X/year for SQL analytics
- SageMaker: $Y/year for ML (separate team, separate governance)
- Kafka + custom ETL: $Z/year for streaming
- Data governance tools: $W/year
- Data engineering team maintaining integrations: N engineers x $200K

Databricks consolidation:
- Single platform replaces 4 tools
- 30-50% infrastructure cost reduction (Photon + serverless)
- 2-3 engineers freed up from integration maintenance
- Faster time-to-insight: weeks -> days for new analytics use cases
- Unified governance: one audit trail for compliance
"
```

## 5.2 Champion Building Strategy

1. **Identify champions**: Find the data engineer frustrated with Hadoop, the data scientist who can't get GPU access, the analyst waiting weeks for data.
2. **Quick win POC**: Build something impressive in 2-3 days that solves their specific pain.
3. **Expand the circle**: Have your champion demo to their peers. Peer influence > vendor pitch.
4. **Executive alignment**: Translate technical wins into business outcomes for CTO/CDO.
5. **Land and expand**: Start with one team, one use case. Prove value. Repeat.

---

# SECTION 6: CODING PREP

Some SA roles include a coding component. For SE/SA hybrids, expect medium-level problems.

## 6.1 Spark Coding Patterns

```python
# Efficiently process SCD Type 2 (Slowly Changing Dimensions)
from delta.tables import DeltaTable

target = DeltaTable.forName(spark, "prod.dims.customers")
source = spark.read.table("staging.raw_customers")

target.alias("t").merge(
    source.alias("s"),
    "t.customer_id = s.customer_id AND t.is_current = true"
).whenMatchedUpdate(
    condition="t.hash_value != s.hash_value",  # Only update if data actually changed
    set={
        "is_current": "false",
        "end_date": "current_date()"
    }
).whenNotMatchedInsert(
    values={
        "customer_id": "s.customer_id",
        "name": "s.name",
        "email": "s.email",
        "hash_value": "s.hash_value",
        "is_current": "true",
        "start_date": "current_date()",
        "end_date": "lit('9999-12-31')"
    }
).execute()

# Insert new version of changed records
changed = source.alias("s").join(
    target.toDF().alias("t"),
    (F.col("s.customer_id") == F.col("t.customer_id")) &
    (F.col("t.is_current") == False) &
    (F.col("t.end_date") == F.current_date()),
    "inner"
).select("s.*")

changed.withColumn("is_current", F.lit(True)) \
       .withColumn("start_date", F.current_date()) \
       .withColumn("end_date", F.lit("9999-12-31")) \
       .write.format("delta").mode("append").saveAsTable("prod.dims.customers")
```

## 6.2 SQL Patterns to Know

```sql
-- Incremental deduplication using QUALIFY (Spark SQL 3.x+)
SELECT *
FROM (
    SELECT *, ROW_NUMBER() OVER (
        PARTITION BY event_id
        ORDER BY processing_time DESC
    ) AS rn
    FROM silver.events
)
WHERE rn = 1;

-- CDC merge pattern
MERGE INTO gold.customers AS target
USING (
    SELECT * FROM (
        SELECT *, ROW_NUMBER() OVER (
            PARTITION BY customer_id ORDER BY updated_at DESC
        ) AS rn
        FROM bronze.customer_changes
        WHERE _commit_version > ${last_processed_version}
    ) WHERE rn = 1
) AS source
ON target.customer_id = source.customer_id
WHEN MATCHED AND source.operation = 'DELETE' THEN DELETE
WHEN MATCHED THEN UPDATE SET *
WHEN NOT MATCHED AND source.operation != 'DELETE' THEN INSERT *;
```

## 6.3 Live Coding / Vibe Coding (SA Demo Sessions)

The JD specifically mentions "Experience practicing live/vibe coding sessions with stakeholders." This means you'll demonstrate Databricks by coding live in notebooks with customers. Practice building a compelling narrative cell-by-cell:

```python
# Typical SA demo flow in a Databricks notebook:

# Cell 1: "Let me show you how easy it is to ingest your data"
df = (spark.readStream
    .format("cloudFiles")
    .option("cloudFiles.format", "json")
    .option("cloudFiles.schemaLocation", "/checkpoints/schema")
    .load("/raw/iot_sensors/"))
display(df)

# Cell 2: "Now let's clean it up with data quality checks"
import dlt
@dlt.table
@dlt.expect_or_drop("valid_reading", "temperature BETWEEN -50 AND 150")
@dlt.expect_or_drop("has_sensor_id", "sensor_id IS NOT NULL")
def silver_sensor_data():
    return dlt.read_stream("bronze_sensors") \
        .withColumn("event_date", F.to_date("timestamp")) \
        .dropDuplicates(["sensor_id", "timestamp"])

# Cell 3: "Let's build a quick ML model right here"
from databricks.automl import classify
summary = classify(
    dataset=spark.table("gold.equipment_features"),
    target_col="failure_next_24h",
    timeout_minutes=10
)
print(f"Best model AUC: {summary.best_trial.metrics['test_roc_auc']:.3f}")

# Cell 4: "And deploy it as an API in one click"
import mlflow
model_uri = f"models:/{summary.best_trial.model_path}"
mlflow.deployments.create_endpoint(
    name="failure-prediction",
    config={"served_models": [{"model_name": "failure_predictor", "model_version": 1}]}
)
```

**Tips for live coding demos:**
- Rehearse until the flow feels natural and conversational
- Have a backup plan (pre-run cells) in case of environment issues
- Narrate what you are doing -- explain the "why" not just the "what"
- Tie each cell back to the customer's problem: "This is how your team would handle the sensor data quality issue you mentioned"

---

# SECTION 7: STUDY PLAN & READING LIST

## 7.1 2-Week Intensive Plan

| Day | Focus | Activities | Hours |
|-----|-------|-----------|-------|
| **1** | Platform overview | Read Databricks Lakehouse whitepaper. Watch "Lakehouse: A New Generation" talk. | 3 |
| **2** | Delta Lake deep dive | Read Delta Lake paper (VLDB 2020). Practice MERGE, time travel, OPTIMIZE in Community Edition. | 4 |
| **3** | Unity Catalog | Read Unity Catalog docs. Understand 3-level namespace, ABAC, lineage, Delta Sharing. | 3 |
| **4** | DLT / Lakeflow | Build a DLT pipeline in Community Edition. Practice expectations, streaming tables, Auto Loader. | 4 |
| **5** | Spark performance | Study Spark UI, AQE, join strategies, skew handling. Practice tuning a slow job. | 4 |
| **6** | ML/AI on Databricks | MLflow tracking/serving, Mosaic AI Vector Search, RAG pattern. Read Mosaic AI docs. | 3 |
| **7** | Competitive landscape | Read Snowflake vs Databricks comparison blogs. Prepare "Why Databricks?" talking points. | 2 |
| **8** | Design scenario A | Practice: Real-time fraud detection design. Write up architecture + present to a friend. | 3 |
| **9** | Design scenario B | Practice: Customer 360 modernization design. Draw architecture diagrams. | 3 |
| **10** | Presentation prep | Build a mock customer presentation (slides/whiteboard). Practice delivering in 30 min. | 4 |
| **11** | Behavioral prep | Write out 6 STAR stories. Practice telling them in 3-4 min each. | 3 |
| **12** | Objection handling | Practice answering "Why not Snowflake?", "What about lock-in?", "How does pricing work?" | 2 |
| **13** | Full mock interview | Do a complete mock: technical Q&A (45 min) + presentation (45 min) with a friend/mentor. | 3 |
| **14** | Review & rest | Review weak areas, reread key docs, rest. | 2 |

## 7.2 4-Week Deep Study Plan (Senior SA)

This is an alternative plan for candidates with more lead time, emphasizing enterprise deal experience, vertical depth, and live demo skills.

| Week | Focus | Key Activities |
|------|-------|---------------|
| **1** | Platform mastery | Study every Databricks component deeply. Build DLT pipeline, practice MERGE/time travel, set up Unity Catalog. Run through Databricks Academy free courses. Get hands-on in Community Edition. |
| **2** | Competitive & vertical prep | Write "Why Databricks over Snowflake?" for 5 scenarios. Research enterprise landscape for target verticals (energy, healthcare, manufacturing). Build 3 vertical-specific use case architectures with diagrams. |
| **3** | Demo & presentation skills | Build a 30-min live demo notebook (ingest -> transform -> ML -> deploy). Practice presenting architecture diagrams. Prepare 5 objection responses. Practice live coding fluently. |
| **4** | Customer skills + Mocks | Write 6 STAR stories (focus: $1M+ deals, executive influence, technical strategy, mentorship). Do 2 full mock presentations with objection handling. Practice TCO/ROI conversations. Review Python coding for live sessions. |

## 7.3 Essential Reading List

### Must-Read (Before Interview)
1. **Delta Lake VLDB Paper**: "Delta Lake: High-Performance ACID Table Storage over Cloud Object Stores"
2. **Databricks Lakehouse Paper**: "Lakehouse: A New Generation of Open Platforms"
3. **Unity Catalog Docs**: https://docs.databricks.com -- Unity Catalog section
4. **Databricks Engineering Blog**: Latest 10 posts (they often inspire interview questions)
5. **Databricks Interview Prep Guide (Field Engineering)**: Available on their careers page
6. **Databricks customer case studies** (10+, across verticals -- energy, healthcare, manufacturing, financial services)
7. **Databricks vs Snowflake comparison materials** (blog posts, analyst reports)
8. **Databricks pricing page** (understand DBUs, serverless vs classic cost model)

### Should-Read (If Time Permits)
9. Spark: The Definitive Guide (Chapters 1-8, 15-19)
10. Delta Lake Internals (transaction log deep dive): Databricks blog series
11. Photon whitepaper / engineering blog post
12. Mosaic AI documentation (Vector Search, Agent Framework)
13. Data + AI Summit keynotes (understand product direction; available on YouTube)
14. Gartner/Forrester reports on data platforms (know analyst positioning)

## 7.4 Hands-On Practice

- **Databricks Community Edition** (free): Build a DLT pipeline, run MERGE operations, explore Spark UI
- **Databricks Academy Free Edition**: Structured learning paths
- **GitHub: databricks/tech-talks**: Notebooks and presentations from Databricks team
- Build a 30-min live demo notebook covering: ingest -> transform -> ML -> deploy (practice until fluent)
