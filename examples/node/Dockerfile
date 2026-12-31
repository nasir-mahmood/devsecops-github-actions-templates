FROM node:24-alpine
# Install security fixes, and remove npm because the running app does not need it
RUN apk upgrade --no-cache && rm -rf /usr/local/lib/node_modules/npm /opt/yarn*
WORKDIR /app
COPY package.json ./
COPY src ./src
USER node
EXPOSE 8080
CMD ["node", "src/server.ts"]
