FROM python:3.13-slim AS base

WORKDIR /app

COPY . .
COPY requirements.txt ./

RUN pip install --upgrade pip "setuptools<81" wheel
RUN pip install -r requirements.txt

RUN ["python", "recommendation_server.py"]