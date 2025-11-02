import time

start = time.perf_counter()

total = 0
for i in range(100001):
    total += i

end = time.perf_counter()

print(total)
print(f"Time taken: {end - start:.6f} seconds")    
