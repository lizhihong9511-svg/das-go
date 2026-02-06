# 注意构建上下文在所有模块所在的目录, 而不是dockerfile所在的目录
# 构建示例: 切换到所有模块所在目录, 执行:  docker build -f .\rail-server\build\docker\fwpf-service-raildefense\Dockerfile -t docker.utpf.cn:445/fwpf/fwpf-service-raildefense:0.2.3 .
# 多阶段构建：提升构建速度，减少镜像大小
# 构建阶段
# 从官方仓库中 Go 基础镜像
FROM docker.utpf.cn/docker.io/library/golang:1.24.4 AS builder

LABEL stage=gobuilder
LABEL maintainer="<wuhanqin@ut.cn>"

ENV MAIN_SERVER_DIR rail-server
ENV RAIL_SERVER_NAME fwpf-service-raildefense
ENV RAIL_SERVER_MAIN_FILE_NAME raildefenseserver
ENV GOPROXY http://pkg.ute.pub/go,direct

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GO111MODULE=on

# 这里镜像的默认gopath为 /go
ENV WORKDIR ${GOPATH}/src/app

WORKDIR $WORKDIR

# go.mod 较少变动, mod 单独进行下载, 没有变更时可以利用镜像缓存层提高编译速度
COPY ./pkg-base/go.mod $WORKDIR/pkg-base/go.mod
COPY ./pkg-base/go.sum $WORKDIR/pkg-base/go.sum
RUN cd ${WORKDIR}/pkg-base && go mod download

COPY ./api/go.mod $WORKDIR/api/go.mod
COPY ./api/go.sum $WORKDIR/api/go.sum
RUN cd ${WORKDIR}/api && go mod download

COPY ./topclient/go.mod $WORKDIR/topclient/go.mod
COPY ./topclient/go.sum $WORKDIR/topclient/go.sum
RUN cd ${WORKDIR}/topclient && go mod download

COPY ./${MAIN_SERVER_DIR}/go.mod $WORKDIR/${MAIN_SERVER_DIR}/go.mod
COPY ./${MAIN_SERVER_DIR}/go.sum $WORKDIR/${MAIN_SERVER_DIR}/go.sum
RUN cd ${WORKDIR}/${MAIN_SERVER_DIR} && go mod download

ADD . $WORKDIR

#RUN cd ${WORKDIR}/pkg-base && go mod tidy \
#&& cd ${WORKDIR}/api && go mod tidy \
#&& cd ${WORKDIR}/topclient && go mod tidy \
#&& cd ${WORKDIR}/rail-server && go mod tidy

RUN  cd ${WORKDIR}/${MAIN_SERVER_DIR}/cmd/${RAIL_SERVER_NAME} && go build -ldflags="-s -w" -o ${WORKDIR}/goapp ${RAIL_SERVER_MAIN_FILE_NAME}.go

# 运行阶段
FROM docker.utpf.cn/docker.io/library/alpine:3.20 as prod

# 设置时区以及安装一些必要的调试工具
RUN apk update --no-cache && apk add --no-cache ca-certificates tzdata curl
ENV TZ Asia/Shanghai

ENV MAIN_SERVER_DIR rail-server
ENV RAIL_SERVER_NAME fwpf-service-raildefense
ENV GOPATH /go
ENV WORKDIR ${GOPATH}/src/app

RUN mkdir -p ${WORKDIR}/log
COPY --from=builder ${WORKDIR}/goapp ${WORKDIR}/goapp
COPY --from=builder ${WORKDIR}/${MAIN_SERVER_DIR}/configs/${RAIL_SERVER_NAME}.yaml ${WORKDIR}/configs/${RAIL_SERVER_NAME}.yaml

EXPOSE 5000

ENTRYPOINT ["/go/src/app/goapp"]
CMD ["-c", "/go/src/app/configs/fwpf-service-raildefense.yaml"]
