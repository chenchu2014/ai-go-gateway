-- Rate limiting script using sliding window counter
-- KEYS[1]: rate limit key (e.g., "gateway:gov:rate:tenant-123")
-- ARGV[1]: current timestamp (seconds)
-- ARGV[2]: time window (seconds, e.g., 60 for per-minute)
-- ARGV[3]: request limit
-- Returns: {allowed (1/0), current_count, ttl}

local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])

-- Get current counter value
local current = redis.call('GET', key)
if not current then
    current = 0
else
    current = tonumber(current)
end

-- Check if limit is exceeded
if current >= limit then
    local ttl = redis.call('TTL', key)
    if ttl < 0 then
        ttl = window
    end
    return {0, current, ttl}
end

-- Increment counter
local newCount = redis.call('INCR', key)

-- Set expiration on first increment
if newCount == 1 then
    redis.call('EXPIRE', key, window)
end

-- Get remaining TTL
local ttl = redis.call('TTL', key)
if ttl < 0 then
    ttl = window
end

return {1, newCount, ttl}

