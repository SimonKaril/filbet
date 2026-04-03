package modules

import "fmt"

const (
	TableMembers    = "fb_members"
	TableMembersKyc = "fb_members_kyc"
)

func GetTableName(table string, db ...string) string {

	if db != nil && len(db) == 1 {
		return fmt.Sprintf("%v.%v", db[0], table)
	}
	if cfg.CommonDBName != "" {
		return fmt.Sprintf("%v.%v", cfg.CommonDBName, table)
	}
	fmt.Println("GetTableName.CommonDBName is required")
	return table
}
