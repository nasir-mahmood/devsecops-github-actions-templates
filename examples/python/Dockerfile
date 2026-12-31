FROM python:3.14-alpine
# Install security fixes
RUN apk upgrade --no-cache
WORKDIR /app
COPY requirements.txt ./
# Remove pip after the install because the running app does not need it
RUN pip install --no-cache-dir -r requirements.txt && pip uninstall -y pip
COPY app.py ./
USER nobody
EXPOSE 8080
CMD ["gunicorn", "--bind", "0.0.0.0:8080", "app:app"]
