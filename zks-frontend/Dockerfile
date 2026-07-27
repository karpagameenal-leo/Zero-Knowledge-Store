# -----------------------------------------
# STAGE 1: Build the React/Vite app
# -----------------------------------------
FROM node:20-alpine AS builder

WORKDIR /app

# Copy package files and install dependencies
COPY package.json package-lock.json* ./
RUN npm install

# Copy the rest of the frontend code
COPY . .

# Build the project for production (creates the /dist folder)
RUN npm run build

# -----------------------------------------
# STAGE 2: Serve with Nginx
# -----------------------------------------
FROM nginx:alpine

# Remove the default Nginx static assets
RUN rm -rf /usr/share/nginx/html/*

# Copy the built Vite assets from Stage 1 to Nginx's serving directory
COPY --from=builder /app/dist /usr/share/nginx/html

# Expose port 80 (default HTTP port)
EXPOSE 80

# Start Nginx and keep it running in the foreground
CMD ["nginx", "-g", "daemon off;"]