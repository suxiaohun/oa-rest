FROM 47.92.71.9:5000/infra/alpine:3.20.0
ADD oa-rest /
COPY .env /
ENTRYPOINT ["/oa-rest"]