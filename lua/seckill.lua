-- 秒杀脚本
-- 1. 参数：优惠券ID，用户ID
-- 2. 检查库存是否充足
-- 3. 检查用户是否已经秒杀过
-- 4. 扣减库存
-- 5. 记录用户秒杀记录

local voucherId = ARGV[1]
local userId = ARGV[2]

-- 库存key
local stockKey = 'seckill:stock:' .. voucherId
-- 秒杀用户key
local orderKey = 'seckill:order:' .. voucherId

-- 检查库存
local stock = tonumber(redis.call('get', stockKey))
if stock <= 0 then
    return 1
end

-- 检查用户是否已经秒杀过
if redis.call('sismember', orderKey, userId) == 1 then
    return 2
end

-- 扣减库存
redis.call('decr', stockKey)
-- 记录用户秒杀记录
redis.call('sadd', orderKey, userId)

return 0