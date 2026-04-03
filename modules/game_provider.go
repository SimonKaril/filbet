package modules

import (
	"database/sql"
	b "github.com/levi380/contrib/borm"
)

// Provider 厂商表
type Provider struct {
	Id           string `json:"id,omitempty" borm:"id" db:"id"`                                  // id
	Name         string `json:"name,omitempty" borm:"name" db:"name"`                            // 厂商名
	EnName       string `json:"en_name,omitempty" borm:"en_name" db:"en_name"`                   // 英文名
	ZhName       string `json:"zh_name,omitempty" borm:"zh_name" db:"zh_name"`                   // 中文名
	TwName       string `json:"tw_name,omitempty" borm:"tw_name" db:"tw_name"`                   // 繁体中文名
	TgName       string `json:"tg_name,omitempty" borm:"tg_name" db:"tg_name"`                   // （菲律宾）Tagalog名
	State        int    `json:"state,omitempty" borm:"state" db:"state"`                         // 1上线 2下线
	Maintained   int    `json:"maintained,omitempty" borm:"maintained" db:"maintained"`          // 维护状态 1正常 2维护中
	Logo         string `json:"logo,omitempty" borm:"logo" db:"logo"`                            // logo
	Logo2        string `json:"logo2,omitempty" borm:"logo2" db:"logo2"`                         // logo2
	Weight       int    `json:"weight,omitempty" borm:"weight" db:"weight"`                      // 权重
	CreatedAt    uint64 `json:"created_at,omitempty" json:"created_at" db:"created_at"`          // 添加时间
	UpdatedAt    uint64 `json:"updated_at,omitempty" json:"updated_at" db:"updated_at"`          // 更新时间
	UpdatedUid   string `json:"updated_uid,omitempty" borm:"updated_uid" db:"updated_uid"`       // 更新人uid
	UpdatedName  string `json:"updated_name,omitempty" borm:"updated_name" db:"updated_name"`    // xx
	MaintainedSt uint64 `json:"maintained_st,omitempty" borm:"maintained_st" db:"maintained_st"` // 维护开始时间
	MaintainedEt uint64 `json:"maintained_et,omitempty" borm:"maintained_et" db:"maintained_et"` // 维护结束时间
	FeeRatio     string `json:"fee_ratio,omitempty" borm:"fee_ratio" db:"fee_ratio"`             // 场馆费
}

// GameProviderMap 厂商map
func GameProviderMap(db *sql.DB) (map[string]Provider, error) {

	var records []Provider
	kv := make(map[string]Provider)

	_, err := b.Table(db, "fb_providers").Where(b.Cond("1=1")).Select(&records)
	if err != nil {
		return kv, err
	}

	for _, it := range records {
		kv[it.Id] = it
	}

	return kv, nil
}

// GameProviderNameMap 厂商name map
func GameProviderNameMap(db *sql.DB) (map[string]Provider, error) {

	var records []Provider
	kv := make(map[string]Provider)

	_, err := b.Table(db, "fb_providers").Where(b.Cond("1=1")).Select(&records)
	if err != nil {
		return kv, err
	}

	for _, it := range records {
		kv[it.Name] = it
	}

	return kv, nil
}

func GameProviderList(db *sql.DB) ([]Provider, error) {

	var records []Provider

	conds := []any{
		b.Cond("1=1"),
	}

	t := b.Table(db, "fb_providers").Debug()
	_, err := t.Where(conds...).OrderBy("weight DESC").Select(&records)

	return records, err
}

func GameProviderIds(db *sql.DB) ([]string, error) {

	var ids []string

	conds := []any{
		b.Cond("1=1"),
	}

	t := b.Table(db, "fb_providers").Debug()
	_, err := t.Fields("id").Where(conds...).OrderBy("weight DESC").Select(&ids)

	return ids, err
}
