#!/bin/bash

set -e

export DOCKER_USERNAME="chfn18"

# Taggversion. Bör ändras till git commit hash.
export VERSION="v1.0.0"


SERVICES=(
    # kommentera bort de tjänster du inte vill bygga och pusha
    "linkdata-service:services/linkdata-service/Dockerfile"
    "phisher-service:services/phisher-service/Dockerfile"
    "api-gateway:api-gateway/Dockerfile"
    "database-service:services/database-service/Dockerfile"
)

echo "Building and pushing images to $DOCKER_USERNAME with tag $VERSION..."


for service_info in "${SERVICES[@]}"; do
    IFS=":" read -r service_name dockerfile_path <<< "$service_info"
    
    IMAGE_TAG="$DOCKER_USERNAME/$service_name:$VERSION"
    
    echo "--- Building $IMAGE_TAG ---"
    
    docker build -t "$IMAGE_TAG" -f "$dockerfile_path" .
    
    echo "--- Pushing $IMAGE_TAG ---"
    
    docker push "$IMAGE_TAG"
    
    echo "--- Done with $service_name ---"
done

echo "All images have been built and pushed successfully."