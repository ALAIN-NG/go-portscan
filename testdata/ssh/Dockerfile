FROM alpine:3.20
RUN apk add --no-cache openssh && ssh-keygen -A
EXPOSE 22
CMD ["/usr/sbin/sshd", "-D", "-e"]