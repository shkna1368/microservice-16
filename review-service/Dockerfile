FROM python:3.14-slim
WORKDIR /app
RUN apt-get update && apt-get install -y pkg-config default-libmysqlclient-dev gcc && rm -rf /var/lib/apt/lists/*
COPY requirements.txt .
RUN pip install --no-cache-dir setuptools && pip install --no-cache-dir -r requirements.txt
COPY . .
RUN mkdir -p /app/logs
CMD ["gunicorn", "reviewproject.wsgi:application", "--bind", "0.0.0.0:8010"]
