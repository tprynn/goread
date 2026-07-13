# go read

A Google Reader clone built with Go on App Engine and AngularJS.

## Application Structure

### Backend (`*.go`)

| File | Responsibility |
|---|---|
| `main.go` | Route registration, middleware (`wrap`, `authWrap`), app entry point |
| `user.go` | User-facing feed/subscription API (`/user/.*`) |
| `tasks.go` | Background task handlers (`/tasks/.*`) — feed fetching, OPML import, PubSubHubbub |
| `session.go` | Session management and Google OAuth login flow |
| `types.go` | Datastore entity types: `Feed`, `Story`, `UserData`, etc. |
| `funcs.go` | Feed parsing and update logic |
| `settings.go` | App-wide constants and tuning parameters |
| `autodiscover.go` | Feed URL autodiscovery |
| `utils.go` | Shared utilities, template data (`Includes`) |

### Frontend (`static/`)

AngularJS SPA. Served as static files via App Engine's static file handler.

### Route Groups

- `/user/.*` — authenticated user API (session-gated via `authWrap`)
- `/tasks/.*` — background tasks triggered by App Engine Task Queue (admin-gated in `app.yaml`)
- `/login/google`, `/login/redirect`, `/logout` — OAuth flow
- `/push` — PubSubHubbub push callback

## Local Development

The app runs locally via `dev_appserver.py` from the Google Cloud SDK, which emulates all bundled services (Datastore, Memcache, Task Queue, Blobstore, Users API).

**Python version:** Use Python 3.10. Python 3.11+ fails due to removal of the `cgi` module which `dev_appserver.py` depends on. (Set with pyenv local 3.10)

```
python /opt/homebrew/share/google-cloud-sdk/bin/dev_appserver.py .
```

Agents - test with curl:

```
curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/
```

Authentication uses the App Engine Users API emulation — dev_appserver shows a fake login form where you enter any email and optionally mark yourself as admin. The `/login/google` OAuth flow does not work locally (requires registered OAuth redirect URIs), but it's not needed since the Users API path is the primary auth mechanism.

## App Engine Bundled Services Dependency

This app uses `app_engine_apis: true` in `app.yaml`, which enables the legacy App Engine bundled services. **The entire backend depends on these.** They are deprecated for 2nd-gen runtimes and will eventually be removed.

| Service | Package | Used for | Modern replacement |
|---|---|---|---|
| Datastore | `appengine/datastore` (via `goon`) | Primary database | Cloud Firestore |
| Memcache | `appengine/memcache` | Caching | Cloud Memorystore (Redis) |
| Task Queue | `appengine/taskqueue` | Background jobs | Cloud Tasks |
| Blobstore | `appengine/blobstore` | OPML file uploads | Cloud Storage |
| Users API | `appengine/user` | Google account identity | Custom OAuth |
| URL Fetch | `appengine/urlfetch` | Outbound HTTP | Standard `net/http` |

The `login: admin` directive in `app.yaml` (on `/tasks/.*` and `/admin/.*`) is also a bundled service feature — it gates routes to GCP project admins at the infrastructure level, before Go code runs.

**Relevant docs:**
- [Bundled services overview & deprecation](https://docs.cloud.google.com/appengine/docs/standard/bundled-services-overview?authuser=0)
- [Access control (`login: admin`)](https://docs.cloud.google.com/appengine/docs/standard/go/services/access?authuser=0)

A migration off bundled services would require replacing all of the above, plus the `login: admin` handler directive (Cloud IAP is the standard replacement).

## Vendored Dependencies

`_third_party/github.com/mjibson/goon` — Datastore ORM. Vendored directly because the original repo (`mjibson/goon`) has moved to a different owner. Imported as `github.com/tprynn/goread/_third_party/github.com/mjibson/goon`. Source is from `v1.1.0`.

All other `_third_party/` packages are similarly vendored in place.
