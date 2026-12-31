// Package match gives every posting an instant, free, local fit score: how many of the skills
// a posting names are already on the CV. No AI and no network are involved, so it
// can rank hundreds of new jobs before any AI time is spent on the best few.
package match

import (
	"regexp"
	"sort"
	"strings"
)

// dictionary of technologies, matched case-insensitively. One canonical name per line group.
var known = map[string]bool{}

// ambiguous are technologies that are also everyday words; they only count when capitalised
// ("React", not "react to"; "Go", not "go fast").
var ambiguous = map[string]bool{"go": true, "react": true, "express": true, "spring": true, "swift": true, "spark": true,
	"rust": true, "unity": true, "dart": true, "rest": true, "node": true, "flutter": true, "excel": true, "ruby": true,
	"rails": true, "julia": true, "elixir": true, "airflow": true, "jest": true, "kafka": true, "redis": true, "c": true, "r": true,
	"beam": true, "bootstrap": true, "echo": true, "gin": true, "chroma": true, "hive": true, "remix": true, "bun": true, "convex": true,
	"drizzle": true, "helm": true, "sentry": true, "argo": true, "triton": true, "vertex": true, "prefect": true, "looker": true}

func init() {
	for _, w := range strings.Fields(`
	python java go javascript typescript rust kotlin swift scala ruby php c# c++ c r julia elixir erlang haskell clojure
	objective-c perl lua dart matlab bash powershell sql nosql graphql html css sass
	react next.js vue nuxt angular svelte remix gatsby redux zustand tailwind bootstrap material-ui mui chakra
	storybook webpack vite babel jquery three.js d3 react-native expo flutter swiftui jetpack android ios
	node.js express nestjs deno bun django flask fastapi spring rails laravel .net asp.net gin gofiber echo
	grpc rest websocket microservices kafka rabbitmq nats celery redis memcached
	postgresql mysql mariadb mongodb sqlite dynamodb cassandra cockroachdb clickhouse elasticsearch opensearch
	snowflake bigquery redshift databricks spark hadoop hive flink beam airflow dagster prefect dbt duckdb
	pandas numpy scipy pytorch tensorflow keras jax sklearn xgboost lightgbm huggingface transformers langchain langgraph
	llamaindex llm rag nlp genai embeddings pgvector pinecone weaviate qdrant milvus chroma opencv cuda triton onnx
	mlflow kubeflow sagemaker vertex bedrock openai gemini mlops
	docker kubernetes helm terraform pulumi ansible aws gcp azure ec2 s3 lambda cloudformation cloudflare vercel netlify
	heroku firebase supabase convex prisma drizzle linux unix git github gitlab bitbucket ci/cd jenkins github-actions
	circleci argo argocd grafana prometheus datadog sentry opentelemetry new-relic splunk elk nginx envoy istio
	figma jira selenium playwright cypress jest vitest pytest junit mocha postman
	oauth jwt saml sso tableau powerbi looker metabase excel etl elt solidity web3 ethereum unity unreal webgl wasm
	`) {
		known[w] = true
	}
}

// aliases fold spellings into one canonical name.
var aliases = map[string]string{
	"golang": "go", "reactjs": "react", "react.js": "react", "nextjs": "next.js", "nodejs": "node.js", "node": "node.js",
	"postgres": "postgresql", "psql": "postgresql", "k8s": "kubernetes", "threejs": "three.js", "scikit-learn": "sklearn",
	"llms": "llm", "websockets": "websocket", "google-cloud": "gcp", "js": "javascript", "ts": "typescript", "mui": "material-ui",
	"springboot": "spring", "spring-boot": "spring", "restful": "rest", "vuejs": "vue", "vue.js": "vue", "angularjs": "angular", "tf": "tensorflow", "hf": "huggingface",
	"amazon-web-services": "aws", "gh-actions": "github-actions", "expressjs": "express", "express.js": "express",
	"dotnet": ".net", "mongo": "mongodb", "es": "elasticsearch", "tailwindcss": "tailwind",
}

// Names of two and more words, folded into one before the text is cut into words.
var phrases = []struct {
	re *regexp.Regexp
	to string
}{
	{regexp.MustCompile(`(?i)\bgoogle cloud( platform)?\b`), " gcp "},
	{regexp.MustCompile(`(?i)\bamazon web services\b`), " aws "},
	{regexp.MustCompile(`(?i)\bgithub actions\b`), " github-actions "},
	{regexp.MustCompile(`(?i)\bspring[ -]boot\b`), " Spring "},
	{regexp.MustCompile(`(?i)\breact native\b`), " react-native "},
	{regexp.MustCompile(`(?i)\bpower ?bi\b`), " powerbi "},
	{regexp.MustCompile(`(?i)\bhugging face\b`), " huggingface "},
	{regexp.MustCompile(`(?i)\bnew relic\b`), " new-relic "},
	{regexp.MustCompile(`(?i)\bscikit[ -]?learn\b`), " sklearn "},
	{regexp.MustCompile(`(?i)\bobjective c\b`), " objective-c "},
	{regexp.MustCompile(`(?i)\b(node|next|vue|three) js\b`), " $1.js "},
	{regexp.MustCompile(`(?i)\blarge language models?\b`), " llm "},
	{regexp.MustCompile(`\bRESTful\b|\bRestful\b|\brestful\b`), " REST "},
	// the same words meaning something else
	{regexp.MustCompile(`\bR ?&(amp;)? ?D\b|\b[CR]['’]|\bSeries [A-Z]\b|\bAmerican Express\b|\bUnity Catalog\b|\bReact Three Fiber\b`), " "},
	{regexp.MustCompile(`\bSpring(,? (of )?20\d\d\b| (semester|term|quarter|graduat|intern|co-op)|( ?/ ?| or | and |, )(Summer|Fall|Autumn|Winter))|\b(Summer|Fall|Autumn|Winter)( ?/ ?| or | and |, )Spring\b`), " "},
}

// implied is what someone who knows one technology knows as well. It counts for the fit of a
// job only: what is written into a CV rests on the CV's own words.
var implied = map[string][]string{
	"postgresql": {"sql"}, "mysql": {"sql"}, "mariadb": {"sql"}, "sqlite": {"sql"}, "snowflake": {"sql"},
	"mongodb": {"nosql"}, "dynamodb": {"nosql"}, "cassandra": {"nosql"}, "redis": {"nosql"},
	"typescript": {"javascript"}, "react": {"javascript"}, "vue": {"javascript"}, "angular": {"javascript", "typescript"}, "svelte": {"javascript"},
	"next.js": {"react", "javascript"}, "react-native": {"react", "javascript"}, "node.js": {"javascript"},
	"express": {"node.js", "javascript"}, "nestjs": {"node.js", "javascript"}, "tailwind": {"css"}, "sass": {"css"}, "bootstrap": {"css"},
	"fastapi": {"python"}, "django": {"python"}, "flask": {"python"}, "pandas": {"python"}, "pytorch": {"python"},
	"spring": {"java"}, "rails": {"ruby"}, "laravel": {"php"}, "asp.net": {".net", "c#"}, "swiftui": {"swift", "ios"}, "jetpack": {"android"},
	"github": {"git"}, "gitlab": {"git"}, "bitbucket": {"git"}, "github-actions": {"ci/cd", "github", "git"}, "jenkins": {"ci/cd"}, "circleci": {"ci/cd"},
	"bigquery": {"sql", "gcp"}, "airflow": {"etl"}, "dbt": {"sql", "elt"}, "emr": {"aws"}, "redshift": {"sql", "aws"}, "pyspark": {"python", "spark"}, "athena": {"aws"},
	"ec2": {"aws"}, "s3": {"aws"}, "lambda": {"aws"}, "langchain": {"llm"}, "langgraph": {"llm"}, "rag": {"llm"},
}

// Shown are the technologies a text shows: the ones it names and the ones those stand for
// (PostgreSQL is SQL).
func Shown(text string) map[string]bool {
	out := Terms(text)
	for t := range Terms(text) {
		for _, up := range implied[t] {
			out[up] = true
		}
	}
	return out
}

// Everyday reports whether the name of a technology is also an ordinary word ("Go", "Spring").
func Everyday(term string) bool { return ambiguous[term] }

var tokenRe = regexp.MustCompile(`[A-Za-z.#][A-Za-z0-9+#./-]*[A-Za-z0-9+#]|[A-Za-z]`)

// Terms extracts known technologies from text.
func Terms(text string) map[string]bool {
	out := map[string]bool{}
	clinical := InClinic(text)
	for _, p := range phrases {
		text = p.re.ReplaceAllString(text, p.to)
	}
	for _, tok := range tokenRe.FindAllString(text, -1) {
		raw := strings.TrimRight(strings.TrimLeft(tok, "/-"), "./-")
		if raw == "" {
			continue
		}
		cands := []string{raw}
		if strings.Contains(raw, "/") && raw != "CI/CD" && !strings.EqualFold(raw, "ci/cd") {
			cands = strings.Split(raw, "/") // "React/Next.js"
		}
		for _, c := range cands {
			lc := strings.ToLower(strings.TrimRight(c, "."))
			if lc == "es" && c != "ES" {
				continue // a word in French and Spanish
			}
			if a, ok := aliases[lc]; ok {
				lc = a
			}
			if !known[lc] || lc == "gcp" && clinical {
				continue
			}
			if ambiguous[lc] || (lc == "node.js" && strings.EqualFold(c, "node")) {
				if c[0] < 'A' || c[0] > 'Z' {
					continue // "go", "react to", "rest of"
				}
				if lc == "rest" && c != "REST" {
					continue
				}
				if (lc == "c" || lc == "r") && c != "C" && c != "R" {
					continue
				}
			}
			out[lc] = true
		}
	}
	// "C" and "R" alone are too easy to misread in prose; only count them when listed with other languages.
	for _, single := range []string{"c", "r"} {
		if out[single] && !(out["python"] || out["java"] || out["c++"] || out["go"] || out["rust"]) {
			delete(out, single)
		}
	}
	return out
}

// Rules names the version of the rules in this file. Raise it when they change, so that the
// numbers already stored are worked out again and the list compares like with like.
const Rules = "4"

// Result is the local fit of one posting.
type Result struct {
	Percent int      `json:"percent"` // 0-100; -1 when the posting names too few skills to judge
	Have    []string `json:"have"`
	Missing []string `json:"missing"`
}

// Score compares the skills of a CV (see Skills) with a posting's. The hiring company's own product
// name (Figma at Figma, Databricks at Databricks) is not counted as a skill to have.
func Score(cvTerms map[string]bool, posting, company string) Result {
	jd, other := Terms(posting), Trades(posting)
	if len(jd) < 3 || len(other) > 2*len(jd) { // work outside software, or beside it
		jd = Skills(posting)
	}
	delete(jd, strings.ToLower(strings.TrimSpace(company)))
	knows := map[string]bool{}
	for t := range cvTerms {
		knows[t] = true
		if t == "excel" || t == "microsoft excel" { // one tool, a technology in one list and an office skill in the other
			knows["excel"], knows["microsoft excel"] = true, true
		}
		for _, u := range implied[t] {
			knows[u] = true
		}
	}
	var have, missing []string
	for t := range jd {
		if knows[t] {
			have = append(have, t)
		} else {
			missing = append(missing, t)
		}
	}
	sort.Strings(have)
	sort.Strings(missing)
	r := Result{Have: have, Missing: missing, Percent: -1}
	// Two phantom "missing" terms damp postings that name little tech: 3 of 3 gives 60%,
	// 12 of 12 gives 85%, so more evidence ranks higher.
	if total := len(have) + len(missing); total >= 3 {
		r.Percent = len(have) * 100 / (total + 2)
	}
	return r
}
