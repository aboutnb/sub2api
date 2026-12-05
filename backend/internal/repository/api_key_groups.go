package repository

import (
	entsql "entgo.io/ent/dialect/sql"
	"github.com/Wei-Shaw/sub2api/ent/apikey"
	"github.com/Wei-Shaw/sub2api/ent/predicate"
)

func apiKeyInGroup(id int64) predicate.APIKey {
	return func(s *entsql.Selector) {
		links := entsql.Table("api_key_smart_route_groups")
		s.Where(entsql.Or(
			entsql.EQ(s.C(apikey.FieldGroupID), id),
			entsql.In(s.C(apikey.FieldID), entsql.Select(links.C("api_key_id")).From(links).Where(entsql.EQ(links.C("group_id"), id))),
		))
	}
}

func apiKeyWithoutRoutingGroup() predicate.APIKey {
	return func(s *entsql.Selector) {
		routes := entsql.Table("api_key_smart_routes")
		s.Where(entsql.And(
			entsql.IsNull(s.C(apikey.FieldGroupID)),
			entsql.NotIn(s.C(apikey.FieldID), entsql.Select(routes.C("api_key_id")).From(routes)),
		))
	}
}
