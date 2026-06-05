import logging
import requests
from rest_framework.views import APIView
from rest_framework.response import Response
from rest_framework import status
from .models import Review
from .serializers import ReviewSerializer

logger = logging.getLogger(__name__)

USER_SERVICE_URL = "http://user-service:8001"
PRODUCT_SERVICE_URL = "http://product-service:8002"

class ReviewListView(APIView):
    def get(self, request):
        reviews = Review.objects.all()
        serializer = ReviewSerializer(reviews, many=True)
        return Response(serializer.data)

    def post(self, request):
        serializer = ReviewSerializer(data=request.data)
        if not serializer.is_valid():
            return Response(serializer.errors, status=status.HTTP_400_BAD_REQUEST)

        user_id = serializer.validated_data["user_id"]
        product_id = serializer.validated_data["product_id"]

        try:
            requests.get(f"{USER_SERVICE_URL}/users/{user_id}", timeout=5)
            requests.get(f"{PRODUCT_SERVICE_URL}/products/{product_id}", timeout=5)
        except requests.RequestException as e:
            logger.warning(f"Service call failed: {e}")

        serializer.save()
        logger.info(f"Review created for product {product_id} by user {user_id}")
        return Response(serializer.data, status=status.HTTP_201_CREATED)
