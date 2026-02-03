#!/usr/bin/env python3
import requests
import sys

token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMjljNzY3MzMtZDc1YS00N2FlLTgwMjEtODQwYmMzZjYyYzIxIiwidXNlcm5hbWUiOiJ0ZXN0dXNlcjEyMyIsImV4cCI6MTc3MDEwMjUxNSwibmJmIjoxNzcwMDk3NTE1LCJpYXQiOjE3NzAwOTc1MTV9.FPyQr0ELBUZn4P-g7hMI05vS3sPmHbPjXQb4mPHVqHc"
headers = {"Authorization": f"Bearer {token}"}
files = {"file": open(r"C:\Users\Silvart\Desktop\fit-track2\uploads\Activity.fit", "rb")}
data = {"sport_type": "road_bike", "name": "Test Activity"}

response = requests.post(
    "http://localhost:8080/api/v1/activities/upload",
    headers=headers,
    files=files,
    data=data,
)
print(f"Status: {response.status_code}")
print(f"Response: {response.text}")
