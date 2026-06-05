package com.microservice.product.resource;

import com.microservice.product.kafka.ProductEventProducer;
import com.microservice.product.model.Product;
import com.microservice.product.repository.ProductRepository;
import jakarta.inject.Inject;
import jakarta.transaction.Transactional;
import jakarta.ws.rs.*;
import jakarta.ws.rs.core.MediaType;
import java.util.List;

@Path("/products")
@Produces(MediaType.APPLICATION_JSON)
@Consumes(MediaType.APPLICATION_JSON)
public class ProductResource {

    @Inject
    ProductRepository repository;

    @Inject
    ProductEventProducer eventProducer;

    @GET
    public List<Product> getAll() {
        return repository.listAll();
    }

    @POST
    @Transactional
    public Product create(Product product) {
        repository.persist(product);
        eventProducer.publishProductUpdated(product);
        return product;
    }
}
