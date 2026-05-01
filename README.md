# pgvector food search demo

A Go CLI that demonstrates semantic vector search using
[pgvector](https://github.com/pgvector/pgvector) and
[pgvectorscale](https://github.com/timescale/pgvectorscale). Food descriptions
are embedded locally via [Ollama](https://ollama.com) (`nomic-embed-text`) and
stored in PostgreSQL. Searches return results ranked by cosine similarity.

```
$ go run . search "6 oz chicken breast and 2 corn tortillas"

Query: "6 oz chicken breast and 2 corn tortillas"

Rank  Name                                Similarity  Description
----  -----------------------------------  ----------  --------------------------------------------------
1     Chicken Tacos                        0.8821      Two corn tortillas filled with grilled chicken b...
2     Burrito Bowl                         0.8654      Cilantro-lime rice, black beans, grilled chicken...
3     Chicken Burrito                      0.8512      Large flour tortilla wrapped with grilled chicke...
```

## Prerequisites

- PostgreSQL with the `vector` and `vectorscale` extensions available
- [Ollama](https://ollama.com) running locally

## Setup

**1. Install and start Ollama**

```bash
brew install ollama
ollama serve          # keep running in background
ollama pull nomic-embed-text
```

**2. Configure the database URL**

Copy `.env.example` to `.env` and set your connection string:

```
DATABASE_URL=postgresql://user:pass@host:5432/dbname?sslmode=require
```

The `.env` file is loaded automatically at startup.

## Usage

**Seed the database** — enables extensions, creates the table, generates
embeddings for 45 foods:

```bash
go run . init
```

**Search for similar foods:**

```bash
go run . search "spicy noodles with peanuts"
go run . search "something with eggs and bacon for breakfast"
go run . search "light summer salad with cheese"
```

Returns the top 5 matches with cosine similarity scores.
