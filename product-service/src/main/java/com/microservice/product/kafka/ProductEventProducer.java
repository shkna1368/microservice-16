package com.microservice.product.kafka;

import com.microservice.product.model.Product;
import io.smallrye.reactive.messaging.kafka.Record;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;
import org.eclipse.microprofile.reactive.messaging.Channel;
import org.eclipse.microprofile.reactive.messaging.Emitter;
import org.jboss.logging.Logger;

@ApplicationScoped
public class ProductEventProducer {
    private static final Logger log = Logger.getLogger(ProductEventProducer.class);

    @Inject
    @Channel("product-updated")
    Emitter<Record<String, String>> emitter;

    public void publishProductUpdated(Product product) {
        String value = "{\"id\":" + product.id + ",\"name\":\"" + product.name + "\",\"price\":" + product.price + ",\"stock\":" + product.stock + "}";
        emitter.send(Record.of(String.valueOf(product.id), value));
        log.infof("Published product.updated event for product %d", product.id);
    }
}
