package com.microservice.product;

import io.quarkus.runtime.Quarkus;
import io.quarkus.runtime.annotations.QuarkusMain;

@QuarkusMain
public class ProductApplication {
    public static void main(String[] args) {
        Quarkus.run(args);
    }
}
