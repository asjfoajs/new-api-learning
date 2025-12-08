package model

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"sync"

	"github.com/asjfoajs/new-api-learning/common"
	"github.com/asjfoajs/new-api-learning/setting/ratio_setting"
)

// var group2model2channels map[string]map[string][]int // enabled channel
var model2channels map[string][]int // enabled channel
var channelsIDM map[int]*Channel    // all channels include disabled
var channelSyncLock sync.RWMutex

func InitChannelCache() {
	//写点假数据不调用数据库
	weight1, weight2, weight3 := uint(10), uint(20), uint(30)
	priority1, priority2, priority3 := int64(1), int64(2), int64(3)

	model2channels = map[string][]int{
		"qwen3-max": {1, 2, 3},
	}
	baseUrl := "https://dashscope.aliyuncs.com/compatible-mode"
	key := "**********"
	channelsIDM = map[int]*Channel{
		1: {Id: 1, Name: "channel1", Status: common.ChannelStatusEnabled, Weight: &weight1, Priority: &priority1, BaseURL: &baseUrl, Key: key},
		2: {Id: 2, Name: "channel2", Status: common.ChannelStatusEnabled, Weight: &weight2, Priority: &priority2, BaseURL: &baseUrl, Key: key},
		3: {Id: 3, Name: "channel3", Status: common.ChannelStatusEnabled, Weight: &weight3, Priority: &priority3, BaseURL: &baseUrl, Key: key},
	}
}

// func InitChannelCache() {
// 	if !common.MemoryCacheEnabled {
// 		return
// 	}
// 	newChannelId2channel := make(map[int]*Channel)
// 	var channels []*Channel
// 	DB.Find(&channels)
// 	for _, channel := range channels {
// 		newChannelId2channel[channel.Id] = channel
// 	}
// 	var abilities []*Ability
// 	DB.Find(&abilities)
// 	groups := make(map[string]bool)
// 	for _, ability := range abilities {
// 		groups[ability.Group] = true
// 	}
// 	newGroup2model2channels := make(map[string]map[string][]int)
// 	for group := range groups {
// 		newGroup2model2channels[group] = make(map[string][]int)
// 	}
// 	for _, channel := range channels {
// 		if channel.Status != common.ChannelStatusEnabled {
// 			continue // skip disabled channels
// 		}
// 		groups := strings.Split(channel.Group, ",")
// 		for _, group := range groups {
// 			models := strings.Split(channel.Models, ",")
// 			for _, model := range models {
// 				if _, ok := newGroup2model2channels[group][model]; !ok {
// 					newGroup2model2channels[group][model] = make([]int, 0)
// 				}
// 				newGroup2model2channels[group][model] = append(newGroup2model2channels[group][model], channel.Id)
// 			}
// 		}
// 	}

// 	// sort by priority
// 	for group, model2channels := range newGroup2model2channels {
// 		for model, channels := range model2channels {
// 			sort.Slice(channels, func(i, j int) bool {
// 				return newChannelId2channel[channels[i]].GetPriority() > newChannelId2channel[channels[j]].GetPriority()
// 			})
// 			newGroup2model2channels[group][model] = channels
// 		}
// 	}

// 	channelSyncLock.Lock()
// 	group2model2channels = newGroup2model2channels
// 	//channelsIDM = newChannelId2channel
// 	for i, channel := range newChannelId2channel {
// 		if channel.ChannelInfo.IsMultiKey {
// 			channel.Keys = channel.GetKeys()
// 			if channel.ChannelInfo.MultiKeyMode == constant.MultiKeyModePolling {
// 				if oldChannel, ok := channelsIDM[i]; ok {
// 					// 存在旧的渠道，如果是多key且轮询，保留轮询索引信息
// 					if oldChannel.ChannelInfo.IsMultiKey && oldChannel.ChannelInfo.MultiKeyMode == constant.MultiKeyModePolling {
// 						channel.ChannelInfo.MultiKeyPollingIndex = oldChannel.ChannelInfo.MultiKeyPollingIndex
// 					}
// 				}
// 			}
// 		}
// 	}
// 	channelsIDM = newChannelId2channel
// 	channelSyncLock.Unlock()
// 	common.SysLog("channels synced from database")
// }

// func SyncChannelCache(frequency int) {
// 	for {
// 		time.Sleep(time.Duration(frequency) * time.Second)
// 		common.SysLog("syncing channels from database")
// 		InitChannelCache()
// 	}
// }

// 随机选择算法
// func GetRandomSatisfiedChannel(group string, model string, retry int) (*Channel, error) {
func GetRandomSatisfiedChannel(model string, retry int) (*Channel, error) {
	// if memory cache is disabled, get channel directly from database
	// if !common.MemoryCacheEnabled { // 如果禁用内存缓存，则直接从数据库获取渠道
	// 	// return GetChannel(group, model, retry)
	// 	return GetChannel(group, model, retry)
	// }
	//正常情况下走上面所以注释掉了

	channelSyncLock.RLock()
	defer channelSyncLock.RUnlock()

	// First, try to find channels with the exact model name.
	// channels := group2model2channels[group][model] // 获取指定组和指定模型的渠道  //渠道是从这里选的

	//我去掉了分组逻辑，所以现在就是直接获取指定模型的渠道
	//写点假数据

	channels := model2channels[model]
	// If no channels found, try to find channels with the normalized model name.
	if len(channels) == 0 { // 如果没有找到指定模型的渠道，则尝试寻找匹配的模型名称的渠道
		normalizedModel := ratio_setting.FormatMatchingModelName(model)
		// channels = group2model2channels[group][normalizedModel]
		channels = model2channels[normalizedModel]
	}

	if len(channels) == 0 { // 如果没有找到指定模型的渠道，则返回 nil
		return nil, nil
	}

	if len(channels) == 1 { // 如果只有一个渠道，则直接返回
		if channel, ok := channelsIDM[channels[0]]; ok {
			return channel, nil
		}
		return nil, fmt.Errorf("数据库一致性错误，渠道# %d 不存在，请联系管理员修复", channels[0])
	}

	uniquePriorities := make(map[int]bool) // 用于存储渠道的优先级
	for _, channelId := range channels {
		if channel, ok := channelsIDM[channelId]; ok {
			uniquePriorities[int(channel.GetPriority())] = true
		} else {
			return nil, fmt.Errorf("数据库一致性错误，渠道# %d 不存在，请联系管理员修复", channelId)
		}
	}
	var sortedUniquePriorities []int // 存储渠道的优先级排序 降序0最高
	for priority := range uniquePriorities {
		sortedUniquePriorities = append(sortedUniquePriorities, priority)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(sortedUniquePriorities))) // 降序

	if retry >= len(uniquePriorities) { //重试次数不能超过渠道的优先级数量
		retry = len(uniquePriorities) - 1
	}
	targetPriority := int64(sortedUniquePriorities[retry]) //如果只有两个优先级0和2，第0次重试是第0优先级，第一次重试是第2优先级，以此类推

	// get the priority for the given retry number // 获取指定重试次数的优先级
	var sumWeight = 0             //总权重的大小
	var targetChannels []*Channel // 目标渠道
	for _, channelId := range channels {
		if channel, ok := channelsIDM[channelId]; ok {
			if channel.GetPriority() == targetPriority {
				sumWeight += channel.GetWeight()
				targetChannels = append(targetChannels, channel)
			}
		} else {
			return nil, fmt.Errorf("数据库一致性错误，渠道# %d 不存在，请联系管理员修复", channelId)
		}
	}

	if len(targetChannels) == 0 {
		//return nil, errors.New(fmt.Sprintf("no channel found, group: %s, model: %s, priority: %d", group, model, targetPriority))
		return nil, errors.New(fmt.Sprintf("no channel found, model: %s, priority: %d", model, targetPriority))
	}

	// smoothing factor and adjustment 平滑系数和调整
	smoothingFactor := 1
	smoothingAdjustment := 0

	if sumWeight == 0 { //如果权重为0
		// when all channels have weight 0, set sumWeight to the number of channels and set smoothing adjustment to 100  当所有通道的权重都为0时，将sumWeight设置为通道数，并将平滑调整设置为100
		// each channel's effective weight = 100 // 每个通道的有效权重=100
		sumWeight = len(targetChannels) * 100
		smoothingAdjustment = 100 // 平滑调整
	} else if sumWeight/len(targetChannels) < 10 { // 当平均权重小于10时，将平滑系数设置为100
		// when the average weight is less than 10, set smoothing factor to 100
		smoothingFactor = 100
	}

	// Calculate the total weight of all channels up to endIdx
	totalWeight := sumWeight * smoothingFactor // 总权重= 权重之和*平滑系数

	// Generate a random value in the range [0, totalWeight)
	randomWeight := rand.Intn(totalWeight) // 生成一个随机值，范围在[0, totalWeight)]

	// Find a channel based on its weight
	for _, channel := range targetChannels { //想象一下 假设有5个渠道，权重分别为10，20，30，40，50 比如落在55那么就是10不行，20不行，最后落在30上
		randomWeight -= channel.GetWeight()*smoothingFactor + smoothingAdjustment
		if randomWeight < 0 {
			return channel, nil
		}
	}
	// return null if no channel is not found // 如果没有找到渠道，则返回 null（理论上不走）
	return nil, errors.New("channel not found")
}

//func CacheGetChannel(id int) (*Channel, error) {
//	if !common.MemoryCacheEnabled {
//		return GetChannelById(id, true)
//	}
//	channelSyncLock.RLock()
//	defer channelSyncLock.RUnlock()
//
//	c, ok := channelsIDM[id]
//	if !ok {
//		return nil, fmt.Errorf("渠道# %d，已不存在", id)
//	}
//	return c, nil
//}
//
//func CacheGetChannelInfo(id int) (*ChannelInfo, error) {
//	if !common.MemoryCacheEnabled {
//		channel, err := GetChannelById(id, true)
//		if err != nil {
//			return nil, err
//		}
//		return &channel.ChannelInfo, nil
//	}
//	channelSyncLock.RLock()
//	defer channelSyncLock.RUnlock()
//
//	c, ok := channelsIDM[id]
//	if !ok {
//		return nil, fmt.Errorf("渠道# %d，已不存在", id)
//	}
//	return &c.ChannelInfo, nil
//}
//
////func CacheUpdateChannelStatus(id int, status int) {
//	if !common.MemoryCacheEnabled {
//		return
//	}
//	channelSyncLock.Lock()
//	defer channelSyncLock.Unlock()
//	if channel, ok := channelsIDM[id]; ok {
//		channel.Status = status
//	}
//	if status != common.ChannelStatusEnabled {
//		// delete the channel from group2model2channels
//		for group, model2channels := range group2model2channels {
//			for model, channels := range model2channels {
//				for i, channelId := range channels {
//					if channelId == id {
//						// remove the channel from the slice
//						group2model2channels[group][model] = append(channels[:i], channels[i+1:]...)
//						break
//					}
//				}
//			}
//		}
//	}
//}
//
//func CacheUpdateChannel(channel *Channel) {
//	if !common.MemoryCacheEnabled {
//		return
//	}
//	channelSyncLock.Lock()
//	defer channelSyncLock.Unlock()
//	if channel == nil {
//		return
//	}
//
//	println("CacheUpdateChannel:", channel.Id, channel.Name, channel.Status, channel.ChannelInfo.MultiKeyPollingIndex)
//
//	println("before:", channelsIDM[channel.Id].ChannelInfo.MultiKeyPollingIndex)
//	channelsIDM[channel.Id] = channel
//	println("after :", channelsIDM[channel.Id].ChannelInfo.MultiKeyPollingIndex)
//}
