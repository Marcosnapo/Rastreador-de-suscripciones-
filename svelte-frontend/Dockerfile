FROM node:20-alpine
WORKDIR /app

COPY package*.json ./
RUN npm install

# Exponemos un PUERTO NUEVO para que no choque con React
EXPOSE 5174

# El comando dev de SvelteKit requiere --host para Docker
CMD ["npm", "run", "dev", "--", "--host", "--port", "5174"]