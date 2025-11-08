#!/bin/bash

docker run --init --rm -v $(pwd):/tmp -p 4010:4010 stoplight/prism:4 mock -h 0.0.0.0 /tmp/api-manager-oas3.json
