import openmeteo_requests
import requests_cache
import pandas as pd
from retry_requests import retry
import pika
from pika import BasicProperties
import json
import time
from dotenv import load_dotenv
import os
from datetime import datetime, timedelta, timezone

load_dotenv()

# Variaveis RABBITMQ
RABBITMQ_HOST = os.getenv('RABBITMQ_HOST')
RABBITMQ_USER = os.getenv('RABBITMQ_USER')
RABBITMQ_PASS = os.getenv('RABBITMQ_PASS')
QUEUE_NAME = os.getenv('QUEUE_NAME')

# Minhas coordenadas (Prata-PB)
LAT = -7.6944
LONG = -37.0833

cache_session = requests_cache.CachedSession('.cache', expire_after = 3600)
retry_session = retry(cache_session, retries = 5, backoff_factor = 0.2)
openmeteo = openmeteo_requests.Client(session = retry_session)

def buscarInformacoes(): 
  url = "https://api.open-meteo.com/v1/forecast"
  params = {
	"latitude": LAT,
	"longitude": LONG,
	"current": ["temperature_2m", "relative_humidity_2m", "weather_code", "wind_speed_10m", "precipitation"],
  "timezone": "America/Sao_Paulo"
  }

  responses = openmeteo.weather_api(url, params=params)
  response = responses[0]

  current = response.Current()

  fuso_pb = timezone(timedelta(hours=-3)) # já que a cidade é fixo, vou fixar o fuso.
  data_local = datetime.fromtimestamp(current.Time(), tz=fuso_pb)

  return {
    "temperatura": current.Variables(0).Value(),
    "umidade": current.Variables(1).Value(),
    "clima": int(current.Variables(2).Value()),
    "valocidadeDoVento": current.Variables(3).Value(),
    "precipitacao": current.Variables(4).Value(),
    "timestamp": data_local.isoformat(),
    "localizacao": "Prata, PB"
  }

def enviarParaFila(dados):
  try:
    credenciais = pika.PlainCredentials(RABBITMQ_USER, RABBITMQ_PASS)
    parametros = pika.ConnectionParameters(host=RABBITMQ_HOST, credentials=credenciais)
    
    connection = pika.BlockingConnection(parametros)
    channel = connection.channel()
    channel.confirm_delivery()
    channel.queue_declare(queue=QUEUE_NAME, durable=True)

    channel.basic_publish(
      exchange='',
      routing_key=QUEUE_NAME,
      body=json.dumps(dados),
      properties=pika.BasicProperties(delivery_mode=2)
    )
    connection.close()
    return True
  except Exception as e:
     print(f"[x] Erro no envio: {e}")
     return False


if __name__ == "__main__":
  print("Coletor iniciado com Open_meteo.")
  time.sleep(5)

  while True:
    try:
        print("Coletando dados...")
        data = buscarInformacoes()
        
        if data:
            if enviarParaFila(data):
                print(" [v] Sucesso. Próxima coleta em 1 hora.")
                time.sleep(3600) 
            else:
                print(" [!] Falha na coleta. Tentando em 10 segundos...")
                time.sleep(10)

    except Exception as e:
        print(f" [X] Erro crítico: {e}")
        print("Tentando reconectar em 10s...")
        time.sleep(10)
       