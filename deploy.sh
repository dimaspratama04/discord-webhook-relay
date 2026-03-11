#!/bin/bash


echo "Deploying Cloud Function..."

gcloud functions deploy discord-webhook-relay \
      --gen2 \
      --runtime go122 \
      --region asia-southeast2 \
      --source . \
      --entry-point WebhookRelay \
      --trigger-http \
      --allow-unauthenticated \
      --env-vars-file env.yaml \
      --cpu 0.5 \
      --memory 256Mi \
      --concurrency 1 \
      

echo "Deploying Cloud Function Successfully..."