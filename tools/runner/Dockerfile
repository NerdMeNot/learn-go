# The one place every program on the site is compiled and run.
#
# Go and the nine comparison languages, every toolchain pinned to an exact version. The site
# prints these versions (from `versions.json`, which `run.py versions` writes), so a reader
# knows exactly what produced each output.
#
# Linux on arm64 on purpose: Go's race detector, and GCC's AddressSanitizer and
# ThreadSanitizer, all work here; CI runs the same architecture, so a local run and a CI run agree.
#
# Bumping a version here changes outputs. Rebuild, re-run `bun run extract`, review the diff.
# Any change to a non-comment line re-runs every cached program (the extract hashes this file).
FROM debian:trixie-slim@sha256:62bd423aeee912639ca8ee681c2b762cb3e25137e0a92b20be455898a9f034ad

ARG GO=1.27.5
ARG GO_SHA256=6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb
# The last release before Go 1.22 changed loop variables to one per iteration. Installed
# beside the current Go, as golang.org/dl would (`go1.21.13 run main.go`).
ARG GO_OLD=1.21.13
ARG GO_OLD_SHA256=2ca2d70dc9c84feef959eb31f2a5aac33eefd8c97fe48f1548886d737bffabd4
ARG STATICCHECK=v0.8.2
ARG GOVULNCHECK=v1.10.0
ARG RUBY=4.0.9
ARG RUBY_SHA256=a8057adb39f51ad6dc3106237504c93dd792bb515837b4fe7817ae21ed7e51f4
ARG PHP=8.6.0
ARG PHP_SHA256=5f84beaa3d763aee1e4feed99bf54ec692c383b322e25626807b589238c3a087
ARG JDK=25.0.5+8
ARG KOTLIN=2.4.21
ARG NODE=24.22.1
ARG TYPESCRIPT=7.0.2
ARG DOTNET=10.0.402

ENV DEBIAN_FRONTEND=noninteractive \
    LANG=C.UTF-8 \
    JAVA_HOME=/opt/jdk \
    DOTNET_ROOT=/opt/dotnet DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 \
    DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1 DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1 \
    NO_COLOR=1 \
    GOTOOLCHAIN=local GOPATH=/root/go GOCACHE=/root/.cache/go-build \
    PATH=/usr/local/go/bin:/root/go/bin:/opt/jdk/bin:/opt/kotlinc/bin:/opt/node/bin:/opt/dotnet:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

# The C and C++ compilers and Python are Debian's, pinned to the exact package version. When
# Debian publishes a fix, the old version leaves the archive and this step fails: bump the
# revision on purpose, rebuild, and review the diff of the outputs.
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl xz-utils unzip make pkg-config \
      gcc-14=14.2.0-19 g++-14=14.2.0-19 gcc=4:14.2.0-1 g++=4:14.2.0-1 libc6-dev \
      python3.13=3.13.5-2+deb13u5 python3=3.13.5-1 \
      libgcc-s1 libstdc++6 zlib1g zlib1g-dev libssl-dev libyaml-dev libffi-dev libonig-dev \
      sqlite3=3.46.1-7+deb13u2 \
    && rm -rf /var/lib/apt/lists/*

# Go, from the official release, checked against the published SHA-256. /usr/local/go is
# where the official installer puts it, so stack traces show the paths a reader's machine does.
RUN set -eu; curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/go.tgz https://go.dev/dl/go${GO}.linux-arm64.tar.gz; \
    echo "${GO_SHA256}  /tmp/go.tgz" | sha256sum -c -; \
    tar -xzf /tmp/go.tgz -C /usr/local; rm /tmp/go.tgz; \
    go telemetry off; go version

# The older Go, side by side: its own GOROOT, and a `go1.21.13` command like the one
# `go install golang.org/dl/go1.21.13@latest` gives.
RUN set -eu; curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/go.tgz https://go.dev/dl/go${GO_OLD}.linux-arm64.tar.gz; \
    echo "${GO_OLD_SHA256}  /tmp/go.tgz" | sha256sum -c -; \
    mkdir /usr/local/go${GO_OLD}; tar -xzf /tmp/go.tgz -C /usr/local/go${GO_OLD} --strip-components=1; rm /tmp/go.tgz; \
    printf '#!/bin/sh\nexec /usr/local/go%s/bin/go "$@"\n' ${GO_OLD} > /usr/local/bin/go${GO_OLD}; chmod +x /usr/local/bin/go${GO_OLD}; \
    go${GO_OLD} version

# staticcheck and govulncheck, built from their pinned module versions with the Go above.
RUN GOBIN=/usr/local/bin go install honnef.co/go/tools/cmd/staticcheck@${STATICCHECK} \
    && GOBIN=/usr/local/bin go install golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK} \
    && rm -rf /root/go/pkg/mod && staticcheck -version && govulncheck -version | head -3

# Ruby, from the official release tarball.
RUN set -eu; curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/ruby.txz https://cache.ruby-lang.org/pub/ruby/${RUBY%.*}/ruby-${RUBY}.tar.xz; \
    echo "${RUBY_SHA256}  /tmp/ruby.txz" | sha256sum -c -; \
    mkdir /tmp/ruby; tar -xJf /tmp/ruby.txz -C /tmp/ruby --strip-components=1; \
    cd /tmp/ruby; ./configure --prefix=/usr/local --disable-install-doc --enable-shared >/dev/null; \
    make -j"$(nproc)" >/dev/null; make install >/dev/null; cd /; rm -rf /tmp/ruby /tmp/ruby.txz; ruby --version

# PHP (the command-line interpreter), from the official release tarball, with the extensions
# a comparison program might reach for: mbstring (Unicode strings), ctype and pcntl.
RUN set -eu; curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/php.txz https://www.php.net/distributions/php-${PHP}.tar.xz; \
    echo "${PHP_SHA256}  /tmp/php.txz" | sha256sum -c -; \
    mkdir /tmp/php; tar -xJf /tmp/php.txz -C /tmp/php --strip-components=1; \
    cd /tmp/php; ./configure --prefix=/usr/local --disable-all --enable-cli --disable-cgi --disable-phpdbg --without-pear \
      --enable-mbstring --enable-ctype --enable-pcntl >/dev/null; \
    make -j"$(nproc)" >/dev/null; make install >/dev/null; cd /; rm -rf /tmp/php /tmp/php.txz; php --version

# Java (Temurin) and Kotlin
RUN set -eu; v=$(echo ${JDK} | sed 's/+/_/'); \
    mkdir /opt/jdk; \
    curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/jdk.tgz "https://github.com/adoptium/temurin25-binaries/releases/download/jdk-${JDK}/OpenJDK25U-jdk_aarch64_linux_hotspot_${v}.tar.gz"; \
    tar -xzf /tmp/jdk.tgz -C /opt/jdk --strip-components=1; rm /tmp/jdk.tgz

RUN set -eu; curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/k.zip https://github.com/JetBrains/kotlin/releases/download/v${KOTLIN}/kotlin-compiler-${KOTLIN}.zip; \
    unzip -q /tmp/k.zip -d /opt; rm /tmp/k.zip

# Node and TypeScript
RUN set -eu; mkdir /opt/node; \
    curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/node.txz https://nodejs.org/dist/v${NODE}/node-v${NODE}-linux-arm64.tar.xz; \
    tar -xJf /tmp/node.txz -C /opt/node --strip-components=1; rm /tmp/node.txz; \
    npm install -g --no-fund --no-audit typescript@${TYPESCRIPT} @types/node@24

# .NET, plus a console project restored once so each C# program builds offline.
RUN curl -sSfL --retry 8 --retry-all-errors --speed-limit 20000 --speed-time 30 -o /tmp/dotnet-install.sh https://dot.net/v1/dotnet-install.sh && bash /tmp/dotnet-install.sh --version ${DOTNET} --install-dir /opt/dotnet \
    && dotnet new console -o /opt/templates/csharp -n Program \
    && dotnet build /opt/templates/csharp -v q

# Warm the caches so the first real job does not pay for them: the standard library built
# plainly and with the race detector (for both Gos), staticcheck's own cache, and kotlinc.
RUN set -eu; mkdir -p /tmp/w && cd /tmp/w; \
    printf 'module example\n\ngo 1.27\n' > go.mod; \
    printf 'package main\n\nimport (\n\t"fmt"\n\t"sync"\n)\n\nfunc main() {\n\tvar wg sync.WaitGroup\n\twg.Add(1)\n\tgo func() { defer wg.Done() }()\n\twg.Wait()\n\tfmt.Println("ok")\n}\n' > main.go; \
    CGO_ENABLED=0 go run main.go; CGO_ENABLED=1 go run -race main.go; go vet ./...; staticcheck ./...; \
    printf 'module example\n\ngo 1.21\n' > go.mod; CGO_ENABLED=0 go${GO_OLD} run main.go; CGO_ENABLED=1 go${GO_OLD} run -race main.go; \
    cd /; rm -rf /tmp/w; \
    echo 'fun main() {}' > /tmp/w.kt && kotlinc /tmp/w.kt -d /tmp/w.jar 2>/dev/null; rm -rf /tmp/w.*

COPY run.py /opt/runner/run.py
WORKDIR /work
ENTRYPOINT ["python3", "/opt/runner/run.py"]
