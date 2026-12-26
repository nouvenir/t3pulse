FROM scratch
ARG TARGETARCH
COPY ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY licenses /usr/share/licenses/t3pulse/
COPY ${TARGETARCH}/t3pulse /usr/local/bin/t3pulse
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/t3pulse"]
