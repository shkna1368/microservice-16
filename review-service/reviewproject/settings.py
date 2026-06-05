import os

SECRET_KEY = "django-insecure-change-me"
DEBUG = True
ALLOWED_HOSTS = ["*"]

INSTALLED_APPS = [
    "django.contrib.contenttypes",
    "django.contrib.auth",
    "rest_framework",
    "reviews",
]

MIDDLEWARE = [
    "django.middleware.common.CommonMiddleware",
]

ROOT_URLCONF = "reviewproject.urls"
WSGI_APPLICATION = "reviewproject.wsgi.application"

DATABASES = {
    "default": {
        "ENGINE": "django.db.backends.mysql",
        "NAME": "reviewdb",
        "USER": "review_user",
        "PASSWORD": "review_pass",
        "HOST": "mysql-db",
        "PORT": "3306",
    }
}

DEFAULT_AUTO_FIELD = "django.db.models.BigAutoField"

os.makedirs("/app/logs", exist_ok=True)
LOGGING = {
    "version": 1,
    "handlers": {
        "file": {
            "class": "logging.FileHandler",
            "filename": "/app/logs/review-service.log",
            "formatter": "default",
        }
    },
    "formatters": {
        "default": {"format": "%(asctime)s - %(name)s - %(levelname)s - %(message)s"}
    },
    "root": {"handlers": ["file"], "level": "INFO"},
}
