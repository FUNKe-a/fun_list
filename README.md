# FunList

Webpage for reviewing media made by directors.

# Deployment

Deploy via the container image.
```
ghcr.io/FUNKe-a/funlist:latest
```

## configuration

environment variables:
| VAR  | DESC                           |
|------|--------------------------------|
| PORT | port used inside the container |

volumes:
| VOL       | DESC             |
|-----------|------------------|
| /app/data | database storage |

# development

It's possible to build the image manually by first building the project with:
```bash
make release
```
Then building the image with podman/docker or other options.
