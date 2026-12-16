FROM python:3.14-slim
WORKDIR /app
ENV PYTHONUNBUFFERED=1
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY comptoir.py .
USER nobody
EXPOSE 8000
CMD ["opentelemetry-instrument", "waitress-serve", "--port=8000", "comptoir:app"]