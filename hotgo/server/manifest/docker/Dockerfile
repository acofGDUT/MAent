FROM loads/alpine:3.8

###############################################################################
#                                INSTALLATION
###############################################################################

ENV WORKDIR                 /app
ADD hack                $WORKDIR/hack/
ADD manifest/config/config.example.yaml $WORKDIR/manifest/config/config.yaml
ADD resource                $WORKDIR/resource/
ADD ./temp/linux_amd64/hotgo $WORKDIR/hotgo
ADD ./temp/linux_amd64/mojing_firmware_ops $WORKDIR/tools/mojing_firmware_ops
ADD ./manifest/docker/entrypoint.sh $WORKDIR/entrypoint.sh
RUN chmod 755 $WORKDIR/hotgo $WORKDIR/tools/mojing_firmware_ops
RUN chmod +x $WORKDIR/entrypoint.sh


###############################################################################
#                                   START
###############################################################################

WORKDIR $WORKDIR
CMD ./entrypoint.sh
