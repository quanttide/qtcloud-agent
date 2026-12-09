# qtcloud-agent provider：多阶段构建。
# 运行时数据源由 QTCLOUD_AGENT_STORE 切换（local 默认；生产 oss，见 store/oss.go）。
# OSS 凭证本地用 ALIYUN_ACCESS_KEY_*，FC 上由角色注入 ALIBABA_CLOUD_*（含 STS token）。
# 依赖均为公共 module（aliyun-oss-go-sdk、golang.org/x/time），经代理拉取，无需 git。

FROM golang:1.26-alpine AS build

WORKDIR /src

ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/qtcloud-agent-server ./cmd/server

FROM alpine:3.20

RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/qtcloud-agent-server /usr/local/bin/qtcloud-agent-server

USER app
EXPOSE 8080

CMD ["/usr/local/bin/qtcloud-agent-server"]
