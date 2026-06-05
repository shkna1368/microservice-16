package com.microservice.user.controller;

import com.microservice.user.kafka.UserEventProducer;
import com.microservice.user.model.User;
import com.microservice.user.repository.UserRepository;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/users")
public class UserController {
    private final UserRepository repository;
    private final UserEventProducer eventProducer;

    public UserController(UserRepository repository, UserEventProducer eventProducer) {
        this.repository = repository;
        this.eventProducer = eventProducer;
    }

    @GetMapping
    public List<User> getAll() {
        return repository.findAll();
    }

    @PostMapping
    public User create(@RequestBody User user) {
        User saved = repository.save(user);
        eventProducer.publishUserCreated(saved);
        return saved;
    }
}
