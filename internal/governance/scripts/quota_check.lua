-- Quota tracking script for token consumption
-- KEYS[1]: quota key (e.g., "gateway:gov:quota:tenant-123")
-- ARGV[1]: current timestamp (seconds)
-- ARGV[2]: tokens to consume
-- ARGV[3]: quota limit (total allowed tokens)
-- ARGV[4]: quota period (seconds, e.g., 2592000 for 30 days)
-- Returns: {allowed (1/0), consumed, remaining, reset_timestamp}

local key = KEYS[1]
local now = tonumber(ARGV[1])
local tokensToConsume = tonumber(ARGV[2])
local quotaLimit = tonumber(ARGV[3])
local quotaPeriod = tonumber(ARGV[4])

-- Get current quota usage
local consumed = redis.call('GET', key)
if not consumed then
    consumed = 0
else
    consumed = tonumber(consumed)
end

-- Calculate remaining quota
local remaining = quotaLimit - consumed

-- Check if quota exceeded
if tokensToConsume > remaining then
    local ttl = redis.call('TTL', key)
    local resetTs = now + (ttl > 0 and ttl or quotaPeriod)
    return {0, consumed, remaining, resetTs}
end

-- Consume tokens
local newConsumed = redis.call('INCRBY', key, tokensToConsume)

-- Set expiration on first consumption
if consumed == 0 then
    redis.call('EXPIRE', key, quotaPeriod)
end

-- Calculate new remaining
local newRemaining = quotaLimit - newConsumed

-- Get reset timestamp
local ttl = redis.call('TTL', key)
local resetTs = now + (ttl > 0 and ttl or quotaPeriod)

return {1, newConsumed, newRemaining, resetTs}

