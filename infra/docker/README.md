# Infra Docker

O `docker-compose.yml` na raiz sobe PostgreSQL, migrations, API e web.

Redis e Traefik foram deixados fora do caminho feliz do MVP para manter o ambiente local simples. Quando jobs assíncronos e roteamento multi-domínio entrarem em produção, esta pasta pode receber `redis.compose.yml` e `traefik/`.

