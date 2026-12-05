# Test-only overlay. The binary is cross-compiled from the reviewed workspace.
# This is not a replacement for the GitHub-built release image.
FROM ghcr.io/aboutnb/aivoza-sub2api@sha256:2fda538d38c716e72f6341c958b68def63f6da244a7e8853e644f13cbc0556af
ARG BINARY_SHA256
LABEL io.aivoza.acceptance="true" io.aivoza.binary.sha256=$BINARY_SHA256
COPY --chown=sub2api:sub2api sub2api /app/sub2api
COPY --chown=sub2api:sub2api resources /app/resources
