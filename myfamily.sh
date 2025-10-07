#!/bin/bash

# Check if HERO_ID is set
if [ -z "$HERO_ID" ]; then
    echo "Error: HERO_ID environment variable is not set"
    exit 1
fi

# Fetch the JSON data and extract relatives for the hero with matching ID
curl -s "https://acad.learn2earn.ng/assets/superhero/all.json" | \
    jq -r --arg id "$HERO_ID" \
    '.[] | select(.id == ($id | tonumber)) | .relatives' | \
    sed 's/"//g'