package modules

import (
	"database/sql"
	"fmt"
	b "github.com/levi380/contrib/borm"
	"strconv"
)

type MemberTree struct {
	Ancestor   string `borm:"ancestor" json:"ancestor,omitempty"` //上级
	Descendant string `borm:"descendant" json:"descendant"`       //下级
	Lvl        int    `borm:"lvl"  json:"lvl,omitempty"`          //层级
}

func MemberTreeInsert(tx *sql.Tx, uid, parentId string) error {

	var (
		err error
	)

	if parentId == "1" || parentId == "" {
		whereArgs := []any{
			uid,
			uid,
		}
		query := `INSERT INTO fb_members_tree (ancestor, descendant, lvl) VALUES (?, ?, 0)`
		_, err = tx.Exec(query, whereArgs...)

		return err
	}

	query := `INSERT INTO fb_members_tree (ancestor, descendant, lvl) (SELECT ancestor, ?, lvl + 1 FROM fb_members_tree WHERE descendant = ? UNION SELECT ?, ?, 0)`
	whereArgs := []any{
		uid,
		parentId,
		uid,
		uid,
	}

	fmt.Println("MemberTreeInsertSQL", uid, query, whereArgs)
	_, err = tx.Exec(query, whereArgs...)
	if err != nil {
		fmt.Println("MemberTreeInsertERR", uid, err)
	}

	return err
}

func MemberTreeIsExist(tx *sql.Tx, uid string) bool {

	var (
		err   error
		conds []any
		num   int
	)

	conds = append(conds, b.Eq("ancestor", uid))
	_, err = b.Table(tx, "fb_members_tree").Debug().Fields("COUNT(1)").Where(conds...).Select(&num)
	if err != nil {
		fmt.Println("MemberTreeGetERR--sql查询错误", err)
		return false
	}
	return num > 0
}

func MemberSubCount(db *sql.DB, ancestor string) (int, error) {

	var count int
	uid, err := strconv.ParseInt(ancestor, 10, 64)
	if err != nil {
		return count, err
	}

	conds := []any{
		b.Eq("ancestor", uid),
		b.Eq("lvl", 1),
	}

	_, err = b.Table(db, "fb_members_tree").Fields("COUNT(1)").Where(conds...).Select(&count)

	return count, err
}
