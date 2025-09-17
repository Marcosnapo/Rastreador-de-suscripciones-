# frontend/Dockerfile

FROM node:20-alpine
WORKDIR /app

COPY package*.json ./
RUN npm install

# Solo instalamos Tailwind como dependencia de desarrollo
RUN npm install -D tailwindcss postcss autoprefixer

EXPOSE 5173
CMD ["npm", "run", "dev", "--", "--host"]