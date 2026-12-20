FROM learngo-runner:dev
RUN apt-get update -qq && apt-get install -y -qq --no-install-recommends postgresql postgresql-17-pgvector >/dev/null 2>&1 && ls /usr/lib/postgresql
