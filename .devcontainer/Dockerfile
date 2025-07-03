# Dockerfile for Go MCP CLI Development
FROM mcr.microsoft.com/devcontainers/javascript-node:22

# Install Go
ARG GO_VERSION=1.23.1
RUN curl -fsSL https://golang.org/dl/go${GO_VERSION}.linux-amd64.tar.gz | tar -xzC /usr/local

# Set up Go environment
ENV PATH=/usr/local/go/bin:$PATH
ENV GOPATH=/go
ENV GO111MODULE=on
ENV CGO_ENABLED=0

# Install zsh and setup (matching your GitHub MCP server pattern)
RUN apt-get update && apt-get install -y zsh tree jq && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

# Pre-install Go tools
RUN go install golang.org/x/tools/gopls@latest && \
    go install golang.org/x/tools/cmd/goimports@latest && \
    go install honnef.co/go/tools/cmd/staticcheck@latest

# Copy .zshrc file to node user's home
COPY --chown=node:node ../dotfiles/.zshrc /home/node/.zshrc

# Set zsh as default shell for the node user (matching your pattern)
RUN chsh -s /bin/zsh node

USER node