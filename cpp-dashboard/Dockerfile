FROM drogonframework/drogon:latest AS builder

WORKDIR /app
COPY . .

RUN rm -rf build && mkdir build && cd build && \
    cmake .. -DCMAKE_BUILD_TYPE=Release && \
    make -j$(nproc)

FROM drogonframework/drogon:latest
WORKDIR /app
COPY --from=builder /app/build/refundly_dashboard .

EXPOSE 8081
CMD ["./refundly_dashboard"]