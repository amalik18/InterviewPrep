# Staff/Senior Deep Dive — Every Concept & Line of Code Explained

This document is your "why behind everything" reference. Read it alongside the study guide.

---

## 1. API Design & Contracts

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

## 2. Error Handling Philosophy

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

## 3. Configuration & Environment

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

## 4. Logging & Observability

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

- **Logs** (what happened): Structured JSON logs → Datadog/Splunk/CloudWatch. Tell you the narrative of what your code did.
- **Metrics** (how much/how fast): Prometheus/StatsD → Grafana dashboards. Numbers like request count, error rate, latency P50/P95/P99.
- **Traces** (the path of a request): OpenTelemetry → Jaeger/Zipkin. Shows how a request flows through your system, with timing for each step.

**What to say**: "I think about observability in three layers: logs tell me what happened, metrics tell me if something is wrong, and traces tell me where the bottleneck is. For this API, I'd start with structured logging and basic metrics (request count, error rate, latency percentiles), then add tracing if we go multi-service."

---

## 5. Middleware & Cross-Cutting Concerns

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

## 6. Testing Strategy

### The Three-Tier Testing Model

```
┌──────────────────────────────────────┐
│        End-to-End Tests              │  Few — slow, brittle, high confidence
│    (real server, real database)       │
├──────────────────────────────────────┤
│        Integration Tests             │  Many — fast, reliable, high signal
│    (TestClient, mocked externals)    │  ← FOCUS HERE for APIs
├──────────────────────────────────────┤
│          Unit Tests                  │  Many — fastest, isolated
│    (pure functions, model validation)│
└──────────────────────────────────────┘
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

## 7. Security Awareness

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

## 8. Deployment & Operations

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
3. All checks pass → PR can be merged
4. Merge to main → automated deploy to staging
5. Smoke tests pass on staging → promote to production
6. Database migrations run before the new code deploys

**What to say**: "Tests run on every PR in CI. Deploys are automated — merge to main deploys to staging, promote to production after smoke tests. Migrations run as a pre-deploy step so the schema is ready before the new code starts."

---

## 9. Design Questions — Complete Answers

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

## 10. How to Practice

1. **Day 1**: Read this deep dive end to end. Run the project. Read every log line.
2. **Day 2**: Delete the code and rebuild from memory. Time yourself.
3. **Day 3**: Do 2 drills under time pressure (30-45 min each). Practice explaining your decisions out loud.
4. **Day 4**: Do a full mock — build the entire project from scratch in 90 min while narrating your decisions to an imaginary interviewer.
5. **Day before**: Review the cheat sheet and design question answers. Get a good night's sleep.

The single biggest differentiator at senior/staff level: **you explain why, not just how**. Every design choice should come with a tradeoff you can articulate.
