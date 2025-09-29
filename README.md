# Stress Tester CLI

Sistema CLI em Go para realizar testes de carga em sites/serviços web.

## 🚀 Funcionalidades

- Testes de carga configuráveis
- Controle de concorrência
- Relatórios detalhados
- Execução via Docker
- Métricas de performance

### Build da imagem Docker:

docker build -t stress-test .

## 📦 Uso da imagem no Docker para criar o container de teste de estresse:

-Parâmetros:
    --url: URL do serviço a ser testado.
    --requests: Número total de requests.
    --concurrency: Número de chamadas simultâneas.

-Comando:
docker run stress-test -url=http://google.com -requests=1000 -concurrency=10