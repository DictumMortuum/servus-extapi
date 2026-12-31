{{- define "file-exporter.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "file-exporter.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{ include "file-exporter.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "file-exporter.dbEnv" -}}
- name: DB_USER
  valueFrom:
    secretKeyRef:
      name: secrets
      key: mariadb-user
- name: DB_PASSWORD
  valueFrom:
    secretKeyRef:
      name: secrets
      key: mariadb-password
{{- end }}

{{/*
Runs a collector in a loop. The output is moved into place once the command
has finished, so the exporter never reads a half-written file.
*/}}
{{- define "file-exporter.collect" -}}
trap 'exit 0' TERM INT
mkdir -p /analytics/metrics /analytics/tmp
while true; do
  timeout 60 "/ko-app/$COLLECTOR" > "/analytics/tmp/$COLLECTOR" || echo "$COLLECTOR failed with exit code $?" >&2
  mv "/analytics/tmp/$COLLECTOR" "/analytics/metrics/$COLLECTOR"
  sleep "$INTERVAL" &
  wait $!
done
{{- end }}
