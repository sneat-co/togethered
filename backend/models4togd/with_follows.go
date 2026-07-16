package models4togd

type FollowKind string

const FollowUser FollowKind = "user"
const FollowSpot FollowKind = "spot"

const FollowLocation FollowKind = "loc"

//func FollowKindCollection(kind FollowKind) string {
//	switch kind {
//	case FollowUser:
//		return "users"
//	case FollowSpot:
//		return "spots"
//	case FollowLocation:
//		return "locations"
//	default:
//		panic(fmt.Sprintf("Unknown follow kind %s", kind))
//	}
//}
//type WithFollows struct {
//	// Follows - each item should have value in FollowIDs as [FollowValue.Following()]
//	Follows map[string]map[string]*FollowValue `json:"follows,omitempty" firestore:"follows,omitempty"`
//}
//
//func (v *WithFollows) IsFollowingTarget(target FollowTarget) bool {
//	_, ok := v.Follows[target.String()]
//	return ok
//}
//
//func (v *WithFollows) IsFollowing(key FollowKey) bool {
//	if _, ok := v.Follows[key.String()]; ok {
//		return true
//	}
//	return false
//}
//
//func (v *WithFollows) GetFollow(kind FollowKind, id string) *FollowValue {
//	//followTarget := NewFollowTarget(kind, id)
//	//targetKey := followTarget.String()
//	return v.Follows[string(kind)][id]
//}
//
//
//func (v *WithFollows) AddFollow(followTarget FollowTarget, value FollowValue) (updates []update.Update) {
//	kindCollection := FollowKindCollection(followTarget.Kind)
//	kindFollows := v.Follows[kindCollection]
//	if kindFollows == nil {
//		kindFollows = make(map[string]*FollowValue)
//		v.Follows[kindCollection] = kindFollows
//	}
//	if follow, ok := kindFollows[followTarget.ID]; !ok {
//		if len(value.Activities) == 0 {
//			value.Activities = []string{All}
//		}
//		if len(value.Weekdays) == 0 {
//			value.Weekdays = []string{All}
//		}
//		kindFollows[followTarget.ID] = &value
//	} else {
//		activitiesChanged := false
//		if value.All() {
//			if !follow.All() {
//				follow.Activities = []string{All}
//				activitiesChanged = true
//			}
//		} else {
//			if follow.All() {
//				follow.Activities = make([]string, 0, len(value.Activities))
//			}
//			for _, activity := range value.Activities {
//				activity = normalizeActivity(activity)
//				if !slices.Contains(follow.Activities, activity) {
//					follow.Activities = append(follow.Activities, activity)
//					activitiesChanged = true
//				}
//			}
//		}
//		if activitiesChanged {
//			updates = append(updates, update.ByFieldPath([]string{"follows", followTarget.ID, "activities"}, follow.Activities))
//		}
//	}
//	return
//}
//
//func (v *WithFollows) RemoveFollow(target FollowTarget, activities []string) (updates []update.Update) {
//	kindCollection := FollowKindCollection(target.Kind)
//	if v.Follows == nil {
//		return updates
//	}
//	kindFollows := v.Follows[kindCollection]
//
//	follow := kindFollows[target.ID]
//	if follow == nil {
//		return
//	}
//
//	activitiesChanged := false
//	if len(activities) == 1 && activities[0] == All {
//		follow.Activities = []string{}
//	} else {
//		for _, activity := range activities {
//			activity = normalizeActivity(activity)
//			follow.Activities = slice.RemoveInPlaceByValue(follow.Activities, activity)
//			activitiesChanged = true
//		}
//	}
//	if len(follow.Activities) == 0 {
//		delete(v.Follows, target.ID)
//		if len(v.Follows) > 0 {
//			updates = append(updates, update.ByFieldPath([]string{"follows", target.ID}, update.DeleteField))
//		} else {
//			updates = append(updates, update.ByFieldName("follows", update.DeleteField))
//		}
//	} else if activitiesChanged {
//		updates = append(updates, update.ByFieldPath([]string{"follows", target.ID, "activities"}, follow.Activities))
//	}
//	return
//}
//
//func (v *WithFollows) GetFollowingCount(kind FollowKind) (count int) {
//	return len(v.Follows[string(kind)])
//}
//
//func (v *WithFollows) Validate() (err error) {
//	for kind, follows := range v.Follows {
//		for k, follow := range follows {
//			if k == "" {
//				return validation.NewErrBadRecordFieldValue("follows."+kind, "has empty string key")
//			}
//			if err = follow.Validate(); err != nil {
//				return validation.NewErrBadRecordFieldValue("follows."+k, err.Error())
//			}
//		}
//
//	}
//	return nil
//}
