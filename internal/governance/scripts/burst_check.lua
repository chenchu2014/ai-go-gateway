-- Burst control script for sudden traffic spikes
-- KEYS[1]: burst key (e.g., "gateway:gov:burst:tenant-123")
-- ARGV[1]: current timestamp (milliseconds)
-- ARGV[2]: burst window (milliseconds, e.g., 1000 for 1 second)
-- ARGV[3]: burst limit
-- Returns: {allowed (1/0), current_burst, retry_after_ms}

local key = KEYS[1]
local nowMs = tonumber(ARGV[1])
local burstWindowMs = tonumber(ARGV[2])
local burstLimit = tonumber(ARGV[3])

-- Remove old entries outside the burst window
local cutoffMs = nowMs - burstWindowMs
redis.call('ZREMRANGEBYSCORE', key, '-inf', cutoffMs)

-- Count current requests in the window
local currentBurst = redis.call('ZCARD', key)

-- Check if burst limit exceeded
if currentBurst >= burstLimit then
    -- Find the oldest request timestamp
    local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
    local retryAfterMs = 0
    if #oldest > 0 then
        local oldestTs = tonumber(oldest[2])
        retryAfterMs = math.ceil((oldestTs + burstWindowMs) - nowMs)
        if retryAfterMs < 0 then
            retryAfterMs = 0
        end
    end
    return {0, currentBurst, retryAfterMs}
end

-- Add current request to the sorted set
redis.call('ZADD', key, nowMs, nowMs)

-- Set expiration to prevent key accumulation (2x window for safety)
redis.call('PEXPIRE', key, burstWindowMs * 2)

return {1, currentBurst + 1, 0}

