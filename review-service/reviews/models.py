from django.db import models

class Review(models.Model):
    product_id = models.IntegerField()
    user_id = models.IntegerField()
    rating = models.IntegerField()
    comment = models.TextField()
    created_at = models.DateTimeField(auto_now_add=True)

    class Meta:
        db_table = "reviews"
