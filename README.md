# FunList

Webpage for reviewing media made by directors.

# Deployment

Deploy via the container image.
```
ghcr.io/funke-a/fun_list:latest
```

## configuration

environment variables:
| VAR  | DESC                           | DEFAULT |
|------|--------------------------------|---------|
| PORT | port used inside the container |  6969   |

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
