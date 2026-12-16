FROM node:26-alpine
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci --omit=dev --fetch-timeout=600000 --fetch-retries=5
COPY potions.js serveur.js telemetrie.js ./
COPY public public/
USER node
EXPOSE 3000
CMD ["node", "--require", "./telemetrie.js", "serveur.js"]