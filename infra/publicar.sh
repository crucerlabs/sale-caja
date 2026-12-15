#!/usr/bin/env bash
# Publishes Caja on Google Cloud: Cloud Run for the server, Cloud SQL (PostgreSQL 18) for the data and
# Secret Manager for passwords. The first run creates everything; later runs only ship the new version.
#   infra/publicar.sh           build, migrate and deploy
#   infra/publicar.sh secreto   store the secret SALE answered to make registro, and restart
# Needs gcloud (signed in with `gcloud auth login`), Docker and infra/produccion.env.
set -euo pipefail
cd "$(dirname "$0")/.."

[ -f infra/produccion.env ] || { echo "Falta infra/produccion.env: copia infra/produccion.env.example y llénalo." >&2; exit 1; }
# shellcheck source=/dev/null
. infra/produccion.env
: "${PROYECTO:?en infra/produccion.env}" "${SALE_CORE_URL:?}" "${SALE_ORIGIN:?}" "${SALE_COBROS_ORIGIN:?}" "${SALE_NEGOCIO_ORIGIN:?}"
region=${REGION:-us-central1}
name=caja
account="$name-run@$PROYECTO.iam.gserviceaccount.com"
g() { gcloud "$@" --project "$PROYECTO" --quiet; }
exists() { g "$@" >/dev/null 2>&1; }

if [ "${1:-}" = secreto ]; then
  # Read hidden so the secret never lands in the terminal history or on screen.
  read -rsp "Secreto que te contestó make registro: " secret && echo
  [[ $secret == whsec_* ]] || { echo "El secreto empieza con whsec_." >&2; exit 1; }
  printf %s "$secret" | g secrets versions add "$name-sale-secret" --data-file=- >/dev/null
  # A new revision reads the latest version of the secret.
  g run services update "$name" --region "$region" --update-env-vars "SECRETO_CAMBIADO=$(date +%s)" >/dev/null
  echo "Listo: Caja ya usa el secreto de SALE."
  exit 0
fi

echo "1/6 Servicios de Google Cloud"
g services enable run.googleapis.com sqladmin.googleapis.com artifactregistry.googleapis.com \
  secretmanager.googleapis.com iam.googleapis.com >/dev/null

echo "2/6 Cuenta con la que corre Caja"
if ! exists iam service-accounts describe "$account"; then
  g iam service-accounts create "$name-run" --display-name "Caja en Cloud Run" >/dev/null
fi
for role in roles/cloudsql.client roles/secretmanager.secretAccessor; do
  g projects add-iam-policy-binding "$PROYECTO" --member "serviceAccount:$account" --role "$role" --condition None >/dev/null
done

echo "3/6 Base de datos (la primera vez tarda unos 10 minutos)"
if ! exists sql instances describe "$name"; then
  # The smallest instance: a store's sales fit with room to spare. Daily backups, kept 7 days.
  g sql instances create "$name" --database-version POSTGRES_18 --edition enterprise --tier db-f1-micro \
    --region "$region" --storage-size 10 --storage-auto-increase --backup-start-time 09:00 \
    --retained-backups-count 7 --deletion-protection --ssl-mode ENCRYPTED_ONLY >/dev/null
fi
connection=$(g sql instances describe "$name" --format 'value(connectionName)')
if ! exists sql databases describe "$name" --instance "$name"; then
  g sql databases create "$name" --instance "$name" >/dev/null
fi
if ! exists secrets describe "$name-database-url"; then
  password=$(openssl rand -hex 24)
  g sql users create "$name" --instance "$name" --password "$password" >/dev/null
  printf %s "postgres://$name:$password@/$name?host=/cloudsql/$connection" |
    g secrets create "$name-database-url" --data-file=- >/dev/null
fi
if ! exists secrets describe "$name-sale-secret"; then
  # Provisional until make registro answers the real one: never the public one in dev/env.sh.
  printf %s "whsec_$(openssl rand -base64 32)" | g secrets create "$name-sale-secret" --data-file=- >/dev/null
fi

echo "4/6 Imagen"
images="$region-docker.pkg.dev/$PROYECTO/$name"
if ! exists artifacts repositories describe "$name" --location "$region"; then
  g artifacts repositories create "$name" --repository-format docker --location "$region" >/dev/null
fi
tag=$(git rev-parse --short HEAD)
[ -z "$(git status --porcelain)" ] || tag="$tag-$(date +%H%M%S)"
image="$images/server:$tag"
gcloud auth configure-docker "$region-docker.pkg.dev" --quiet >/dev/null 2>&1
docker buildx build --platform linux/amd64 --provenance=false --push -t "$image" .

echo "5/6 Migraciones"
# The tables change before the code that uses them arrives.
g run jobs deploy "$name-migrate" --region "$region" --image "$image" --command /server --args migrate \
  --service-account "$account" --set-cloudsql-instances "$connection" \
  --set-secrets "MODULE_DATABASE_URL=$name-database-url:latest" >/dev/null
g run jobs execute "$name-migrate" --region "$region" --wait >/dev/null

echo "6/6 Servidor"
g run deploy "$name" --region "$region" --image "$image" --service-account "$account" \
  --allow-unauthenticated --set-cloudsql-instances "$connection" --max-instances 3 \
  --set-env-vars "SALE_CORE_URL=$SALE_CORE_URL,SALE_ORIGIN=$SALE_ORIGIN,SALE_COBROS_ORIGIN=$SALE_COBROS_ORIGIN,SALE_NEGOCIO_ORIGIN=$SALE_NEGOCIO_ORIGIN" \
  --set-secrets "MODULE_DATABASE_URL=$name-database-url:latest,SALE_MODULE_SECRET=$name-sale-secret:latest" >/dev/null

url=$(g run services describe "$name" --region "$region" --format 'value(status.url)')
echo
echo "Caja está en $url"
curl -fsS "$url/ready" >/dev/null && echo "Contesta bien."
echo "Si es la primera vez: make registro SALE=$SALE_CORE_URL DIRECCION=$url, y luego make secreto."
