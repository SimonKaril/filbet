package modules

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	cbor "github.com/fxamacker/cbor/v2"
	"strconv"
	"strings"
	"time"

	b "github.com/levi380/contrib/borm"
	"github.com/levi380/contrib/helper"
	redis "github.com/redis/go-redis/v9"
	"github.com/valyala/fasthttp"
)

const (
	BaseURL       = "https://ph-api.advance.ai" // 或根据区域选择 sg-api.advance.ai 等
	accessKey     = "4d14293a0f099705"          // 替换为您的 Access Key
	secretKey     = "dfc29a543f2f780e"
	webbookSecret = "fSllFUtVAoWMO3HuU473n1SHkWNhnq9lEKhTRy2uKug="
)

type MemberKyc struct {
	Uid                 string `json:"uid" borm:"uid" db:"uid"`
	CreatedAt           int64  `json:"created_at" borm:"created_at" db:"created_at"`             // 创建时间
	UpdatedAt           int64  `json:"updated_at" borm:"updated_at" db:"updated_at"`             // 创建时间
	Phone               string `json:"phone" borm:"phone" db:"phone"`                            // 手机号
	FirstName           string `json:"first_name" borm:"first_name" db:"first_name"`             // first_name
	MiddleName          string `json:"middle_name" borm:"middle_name" db:"middle_name"`          // middle_name
	LastName            string `json:"last_name" borm:"last_name" db:"last_name"`                // last_name
	Birthday            string `json:"birthday" borm:"birthday" db:"birthday"`                   // 生日
	CountryCode         string `json:"country_code" borm:"country_code" db:"country_code"`       // 国家区号
	NearestBranch       string `json:"nearest_branch" borm:"nearest_branch" db:"nearest_branch"` // 分行
	IdType              string `json:"id_type" borm:"id_type" db:"id_type"`                      // 证件类型
	IdNumber            string `json:"id_number" borm:"id_number" db:"id_number"`                // 证件编号
	Gender              string `json:"gender" borm:"gender" db:"gender"`                         // 性别
	Attachments         string `json:"attachments" borm:"attachments" db:"attachments"`
	ExtraDetails        string `json:"extra_details" borm:"extra_details" db:"extra_details"`
	PlaceOfBirth        string `json:"place_of_birth" borm:"place_of_birth" db:"place_of_birth"`
	Nationality         string `json:"nationality" borm:"nationality" db:"nationality"`
	CurrentAddress      string `json:"current_address" borm:"current_address" db:"current_address"`
	PermanentAddress    string `json:"permanent_address" borm:"permanent_address" db:"permanent_address"`
	NatureOfWork        string `json:"nature_of_work" borm:"nature_of_work" db:"nature_of_work"`
	SourceOfIncome      string `json:"source_of_income" borm:"source_of_income" db:"source_of_income"`
	Occupation          string `json:"occupation" borm:"occupation" db:"occupation"`
	Tokens              string `json:"tokens" borm:"tokens" db:"tokens"`
	BlacklistStatus     int    `json:"blacklist_status" borm:"blacklist_status" db:"blacklist_status"`
	Issue               string `json:"issue" borm:"issue" db:"issue"`
	IssueMsg            string `json:"issue_msg" borm:"issue_msg" db:"issue_msg"`
	IssueFields         string `json:"issue_fields" borm:"issue_fields" db:"issue_fields"`
	Status              string `json:"status" borm:"status" db:"status"` // 状态
	Comment             string `json:"comment" borm:"comment" db:"comment"`
	Reviewer            string `json:"reviewer" borm:"reviewer" db:"reviewer"`
	ReviewTimes         int    `json:"review_times" borm:"review_times" db:"review_times"`
	OcrStatus           int    `json:"ocr_status" borm:"ocr_status" db:"ocr_status"`
	Ocr                 string `json:"ocr" borm:"ocr" db:"ocr"`
	ExternalInformation string `json:"external_information" borm:"external_information" db:"external_information"`
	Version             string `json:"version" borm:"version" db:"version"`
	Source              string `json:"source" borm:"source" db:"source"` // 渠道来源 (default, admin)
	Nickname            string `json:"nickname" borm:"nickname" db:"nickname"`
	Username            string `json:"username" borm:"username" db:"username"`
	RegCreatedAt        int    `json:"reg_created_at" borm:"reg_created_at" db:"reg_created_at"`
	RegIp               string `json:"reg_ip" borm:"reg_ip" db:"reg_ip"`
	KycStatus           int    `json:"kyc_status" borm:"kyc_status" db:"kyc_status"` // 0-Pending，2-Under Review，3-Resubmit Required，5-Approved
	//CreatedTime         time.Time `json:"created_time" borm:"created_time"`     //分区时间戳(等于created_at)
	Sid         int64  `json:"sid" borm:"sid" db:"sid"`                            // 店铺id
	SignatureId string `json:"signature_id" borm:"signature_id" db:"signature_id"` // 店铺id
	UserMessage string `json:"user_message" borm:"user_message" db:"user_message"` // 店铺id
}

type MembersEkycFace struct {
	Id                  string `json:"id" borm:"id" db:"id"`
	SignatureId         string `json:"signatureId" borm:"signatureId" db:"signatureId"`
	OverallResult       string `json:"overallResult" borm:"overallResult" db:"overallResult"`
	IdvResult           string `json:"idvResult" borm:"idvResult" db:"idvResult"`
	ErrorCode           string `json:"errorCode" borm:"errorCode" db:"errorCode"`
	FaceResult          string `json:"faceResult" borm:"faceResult" db:"faceResult"`
	FaceLivenessScore   string `json:"faceLivenessScore" borm:"faceLivenessScore" db:"faceLivenessScore"`
	FaceSimilarityScore string `json:"faceSimilarityScore" borm:"faceSimilarityScore" db:"faceSimilarityScore"`
	OcrResult           string `json:"ocrResult" borm:"ocrResult" db:"ocrResult"`
	DocFrontImage       string `json:"docFrontImage" borm:"docFrontImage" db:"docFrontImage"`
	DocBackImage        string `json:"docBackImage" borm:"docBackImage" db:"docBackImage"`
	DocTypefront        string `json:"docTypefront" borm:"docTypefront" db:"docTypefront"`
	DocTypeback         string `json:"docTypeback" borm:"docTypeback" db:"docTypeback"`
	Idnumber            string `json:"idnumber" borm:"idnumber" db:"idnumber"`
	FullAdress          string `json:"fullAdress" borm:"fullAdress" db:"fullAdress"`
	PlaceofBirth        string `json:"placeofBirth" borm:"placeofBirth" db:"placeofBirth"`
	Nationality         string `json:"nationality" borm:"nationality" db:"nationality"`
	Gender              string `json:"gender" borm:"gender" db:"gender"`
	Birthday            string `json:"birthday" borm:"birthday" db:"birthday"`
	LastName            string `json:"lastName" borm:"lastName" db:"lastName"`
	MiddleName          string `json:"middleName" borm:"middleName" db:"middleName"`
	FirstName           string `json:"firstName" borm:"firstName" db:"firstName"`
	FaceDetail          string `json:"faceDetail" borm:"faceDetail" db:"faceDetail"`
	DocDetail           string `json:"docDetail" borm:"docDetail" db:"docDetail"`
	FeeDetail           string `json:"feeDetail" borm:"feeDetail" db:"feeDetail"`
	CountryCodeIso3     string `json:"countryCodeIso3" borm:"countryCodeIso3" db:"countryCodeIso3"`
	InputParameters     string `json:"inputParameters" borm:"inputParameters" db:"inputParameters"`
	BizId               string `json:"bizId" borm:"bizId" db:"bizId"`
	Uid                 string `json:"uid" borm:"uid" db:"uid"`
	Url                 string `json:"url" borm:"url" db:"url"`
	CreatedAt           int64  `json:"created_at" borm:"created_at" db:"created_at"`
	UpdatedAt           int64  `json:"updated_at" borm:"updated_at" db:"updated_at"`
}

type MembersEkycLog struct {
	Id          string `json:"id" borm:"id"`
	Action      string `json:"action" borm:"action"`
	Before      int64  `json:"before" borm:"befores"`
	After       int    `json:"after" borm:"afters"`
	Remark      string `json:"remark" borm:"remark"`
	CreatedAt   int64  `json:"created_at" borm:"created_at"`
	CreatedName string `json:"created_name" borm:"created_name"`
	Uid         string `json:"uid" borm:"uid"`
}

type MemberEkycConfig struct {
	Id         string `json:"id" borm:"id" db:"id"`
	Ekyc       int    `json:"ekyc" borm:"ekyc" db:"ekyc"`
	AutoReview int    `json:"auto_review" borm:"auto_review" db:"auto_review"`
}

// KycSameCount 对应fb_kyc_same_count表的结构
type KycSameCount struct {
	ID         int64  `borm:"id" json:"id"`
	FirstName  string `borm:"first_name" json:"first_name"`
	MiddleName string `borm:"middle_name" json:"middle_name"`
	LastName   string `borm:"last_name" json:"last_name"`
	Birthday   string `borm:"birthday" json:"birthday"`
	Gender     string `borm:"gender" json:"gender"`
	Hash       string `borm:"hashs" json:"hashs"`
	Count      int    `borm:"counts" json:"counts"`
}

type KycStateRule struct {
	Login       bool
	ChangePwd   bool
	ChangeUname bool
	Deposit     bool
	Withdraw    bool
	Game        bool
}

type KycQueueInfo struct {
	Uid        string `json:"uid"`
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	LastName   string `json:"last_name"`
	Birthday   string `json:"birthday"`
	Gender     string `json:"gender"`

	BeforeHash string `json:"before_hash"`
	Hash       string `json:"hash"`
}

type TokenRequest struct {
	AccessKey    string `json:"accessKey"`
	Signature    string `json:"signature"`
	Timestamp    int64  `json:"timestamp"`
	PeriodSecond int    `json:"periodSecond"`
}

type TokenResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Token       string `json:"token"`
		ExpiredTime int64  `json:"expiredTime"`
	} `json:"data"` // 生成的 Token 字符串
}

type EkycResult struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		SignatureId   string `json:"signatureId"`
		OverallResult string `json:"overallResult"`
		IdvResult     string `json:"idvResult"`
		ErrorCode     string `json:"errorCode"`
		FaceDetail    struct {
			FaceResult          string  `json:"faceResult"`
			FaceImageFar        string  `json:"faceImageFar"`
			FaceImageNear       string  `json:"faceImageNear"`
			AuditImageUrl       string  `json:"auditImageUrl"`
			FaceLivenessScore   float64 `json:"faceLivenessScore"`
			FaceSimilarityScore float64 `json:"faceSimilarityScore"`
			EventDetails        []struct {
				Event           string `json:"event"`
				Result          string `json:"result"`
				CreateTimestmap int64  `json:"createTimestmap"` // 匹配 JSON 中的拼写错误
			} `json:"eventDetails"`
		} `json:"faceDetail"`
		DocDetail struct {
			OcrResult     string `json:"ocrResult"`
			DocFrontImage string `json:"docFrontImage"`
			DocBackImage  string `json:"docBackImage"`
			DocType       struct {
				Front string `json:"front"`
				Back  string `json:"back"`
			} `json:"docType"`
			SubDocType struct {
				Front string `json:"front"`
				Back  string `json:"back"`
			} `json:"subDocType"`
			OcrInfo struct {
				Front struct {
					IdNumber         string   `json:"idNumber"`
					DocumentNumber   string   `json:"documentNumber"`
					FullName         string   `json:"fullName"`
					FullNameLocal    string   `json:"fullNameLocal"`
					LastName         string   `json:"lastName"`
					LastNameLocal    string   `json:"lastNameLocal"`
					FirstName        string   `json:"firstName"`
					FirstNameLocal   string   `json:"firstNameLocal"`
					MiddleName       string   `json:"middleName"`
					MiddleNameLocal  string   `json:"middleNameLocal"`
					Birthday         string   `json:"birthday"`
					DobDay           string   `json:"dobDay"`
					DobMonth         string   `json:"dobMonth"`
					DobYear          string   `json:"dobYear"`
					ExpiryDate       string   `json:"expiryDate"`
					ExpiryDay        string   `json:"expiryDay"`
					ExpiryMonth      string   `json:"expiryMonth"`
					ExpiryYear       string   `json:"expiryYear"`
					DaysToExpiry     string   `json:"daysToExpiry"`
					IssueDate        string   `json:"issueDate"`
					IssueDay         string   `json:"issueDay"`
					IssueMonth       string   `json:"issueMonth"`
					IssueYear        string   `json:"issueYear"`
					DaysFromIssue    string   `json:"daysFromIssue"`
					State            string   `json:"state"`
					City             string   `json:"city"`
					District         string   `json:"district"`
					Subdistrict      string   `json:"subdistrict"`
					FullAddress      string   `json:"fullAddress"`
					Postcode         string   `json:"postcode"`
					PlaceOfBirth     string   `json:"placeOfBirth"`
					IssuerAuthority  string   `json:"issuerAuthority"`
					IssuerPlace      string   `json:"issuerPlace"`
					Gender           string   `json:"gender"`
					Height           string   `json:"height"`
					Weight           string   `json:"weight"`
					EyeColor         string   `json:"eyeColor"`
					BloodType        string   `json:"bloodType"`
					Religion         string   `json:"religion"`
					Nationality      string   `json:"nationality"`
					IssuerCountry    string   `json:"issuerCountry"`
					CountryCode      string   `json:"countryCode"`
					PassportType     string   `json:"passportType"`
					VehicleClass     string   `json:"vehicleClass"`
					Restrictions     string   `json:"restrictions"`
					Endorsement      string   `json:"endorsement"`
					Others           struct{} `json:"others"`
					Side             string   `json:"side"`
					GenderLocal      string   `json:"genderLocal"`
					NationalityLocal string   `json:"nationalityLocal"`
				} `json:"front"`
				Back struct {
					IdNumber         string   `json:"idNumber"`
					DocumentNumber   string   `json:"documentNumber"`
					FullName         string   `json:"fullName"`
					FullNameLocal    string   `json:"fullNameLocal"`
					LastName         string   `json:"lastName"`
					LastNameLocal    string   `json:"lastNameLocal"`
					FirstName        string   `json:"firstName"`
					FirstNameLocal   string   `json:"firstNameLocal"`
					MiddleName       string   `json:"middleName"`
					MiddleNameLocal  string   `json:"middleNameLocal"`
					Birthday         string   `json:"birthday"`
					DobDay           string   `json:"dobDay"`
					DobMonth         string   `json:"dobMonth"`
					DobYear          string   `json:"dobYear"`
					ExpiryDate       string   `json:"expiryDate"`
					ExpiryDay        string   `json:"expiryDay"`
					ExpiryMonth      string   `json:"expiryMonth"`
					ExpiryYear       string   `json:"expiryYear"`
					DaysToExpiry     string   `json:"daysToExpiry"`
					IssueDate        string   `json:"issueDate"`
					IssueDay         string   `json:"issueDay"`
					IssueMonth       string   `json:"issueMonth"`
					IssueYear        string   `json:"issueYear"`
					DaysFromIssue    string   `json:"daysFromIssue"`
					State            string   `json:"state"`
					City             string   `json:"city"`
					District         string   `json:"district"`
					Subdistrict      string   `json:"subdistrict"`
					FullAddress      string   `json:"fullAddress"`
					Postcode         string   `json:"postcode"`
					PlaceOfBirth     string   `json:"placeOfBirth"`
					IssuerAuthority  string   `json:"issuerAuthority"`
					IssuerPlace      string   `json:"issuerPlace"`
					Gender           string   `json:"gender"`
					Height           string   `json:"height"`
					Weight           string   `json:"weight"`
					EyeColor         string   `json:"eyeColor"`
					BloodType        string   `json:"bloodType"`
					Religion         string   `json:"religion"`
					Nationality      string   `json:"nationality"`
					IssuerCountry    string   `json:"issuerCountry"`
					CountryCode      string   `json:"countryCode"`
					PassportType     string   `json:"passportType"`
					VehicleClass     string   `json:"vehicleClass"`
					Restrictions     string   `json:"restrictions"`
					Endorsement      string   `json:"endorsement"`
					Side             string   `json:"side"`
					Others           struct{} `json:"others"`
					GenderLocal      string   `json:"genderLocal"`
					NationalityLocal string   `json:"nationalityLocal"`
				} `json:"back"`
			} `json:"ocrInfo"`
			QualityLabels struct {
				Front struct {
					IsBlur     bool `json:"isBlur"`
					IsDim      bool `json:"isDim"`
					IsExposure bool `json:"isExposure"`
				} `json:"front"`
				Back interface{} `json:"back"`
			} `json:"qualityLabels"`
			ForgeryLabels []string `json:"forgeryLabels"`
			EventDetails  []struct {
				Event           string `json:"event"`
				Result          string `json:"result"`
				CreateTimestmap int64  `json:"createTimestmap"`
			} `json:"eventDetails"`
		} `json:"docDetail"`
		FeeDetail []struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"feeDetail"`
		CountryCodeIso3 string `json:"countryCodeIso3"`
		InputParameters struct {
			ReturnUrl          string `json:"returnUrl"`
			FailReturnUrl      string `json:"failReturnUrl"`
			CallbackUrl        string `json:"callbackUrl"`
			BizId              string `json:"bizId"`
			UserId             string `json:"userId"`
			Region             string `json:"region"`
			Language           string `json:"language"`
			PrefersColorScheme string `json:"prefersColorScheme"`
			IgnoreFailWhenJump bool   `json:"ignoreFailWhenJump"`
			BizCode            string `json:"bizCode"`
			DocType            string `json:"docType"`
			ProductLevel       string `json:"productLevel"`
		} `json:"inputParameters"`
	} `json:"data"`
	Extra           string `json:"extra"`
	TransactionId   string `json:"transactionId"`
	PricingStrategy string `json:"pricingStrategy"`
}

func KycFlushOne(db *sql.DB, red *redis.ClusterClient, uid string) error {

	var (
		mk  MemberKyc
		t   = b.Table(db, GetTableName(TableMembersKyc)).Debug()
		key = fmt.Sprintf("kyc:%s", uid)
		// draft,pending,approved,rejected,final_rejected
		condSli = []interface{}{b.In("kyc_status", []int{KycPending, KycUnderReview, KycResubmitRequired, KycApproved})}
	)
	uidInt, err1 := strconv.ParseInt(uid, 10, 64)
	if err1 != nil {
		return err1
	}
	fmt.Printf("KycFlushOne debug log uid: %s, key: %s \n", uid, key)

	_ = red.Del(ctx, key).Err()

	condSli = append(condSli, b.Eq("uid", uidInt))

	n, err := t.Where(condSli...).Select(&mk)
	if err != nil {
		fmt.Printf("KycFlushOne db err %v \n", err)

		return errors.New("db err")
	}

	if n == 0 {
		return errors.New("member_kyc not exist")
	}

	payload, _ := cbor.Marshal(mk)
	vv := fmt.Sprintf("%s|%s", mk.IdType, mk.IdNumber)

	pipe := red.Pipeline()
	pipe.Set(ctx, key, payload, 0)
	pipe.HSet(ctx, "kyc:id_number", vv, uid)
	_, err = pipe.Exec(ctx)

	if err != nil {
		fmt.Printf("KycFlushOne redis err %v \n", err)

		return errors.New("redis err")
	}

	return nil
}

func KycDetail(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, uid string) (MemberKyc, error) {

	c := ctx
	if fctx != nil {
		c = fctx
	}

	var (
		mk  MemberKyc
		t   = b.Table(db, GetTableName(TableMembersKyc)).Debug()
		key = fmt.Sprintf("kyc:%s", uid)
	)

	fmt.Printf("KycDetail debug log uid: %s, key: %s \n", uid, key)

	payload, err := red.Get(c, key).Bytes()
	if len(payload) == 0 || err != nil {
		uidInt, err1 := strconv.ParseInt(uid, 10, 64)
		if err1 != nil {
			return MemberKyc{}, err1
		}
		_, err = t.Where(b.Eq("uid", uidInt)).Select(&mk)
		if err != nil {
			fmt.Printf("KycDetail t.Debug() Select err:%v \n", err.Error())

			return mk, errors.New("db err")
		}
		return mk, nil
	}

	err = cbor.Unmarshal(payload, &mk)
	if err != nil {
		fmt.Printf("KycDetail Unmarshal err %v \n", err)

		return mk, errors.New("cbor unmarshal failure")
	}
	return mk, nil
}

func KycByIdNumber(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, idType, idNumber string) (MemberKyc, error) {

	var (
		mk  MemberKyc
		t   = b.Table(db, GetTableName(TableMembersKyc)).Debug()
		key = fmt.Sprintf("%s|%s", idType, idNumber)
		// draft,pending,approved,rejected,final_rejected
		condSli = []interface{}{b.In("status", []string{"approved", "final_rejected"})}
	)

	uid, err := red.HGet(fctx, "kyc:id_number", key).Result()

	fmt.Printf("KycByIdNumber debug log idType: %s, idNumber: %s, key: %s, uid: %s, key: %v \n", idType, idNumber, key, uid, err)

	if len(uid) == 0 || err != nil {

		condSli = append(condSli, b.Eq("id_type", idType))
		condSli = append(condSli, b.Eq("id_number", idNumber))

		_, err = t.Where(condSli...).Select(&mk)
		if err != nil {
			fmt.Printf("KycByIdNumber t.Debug() Select err:%v \n", err.Error())

			return mk, errors.New("db err")
		}

		return mk, nil
	}

	key = fmt.Sprintf("kyc:%s", uid)

	fmt.Printf("KycByIdNumber debug log idType: %s, idNumber: %s, uid: %s, key: %s \n", idType, idNumber, uid, key)

	payload, err := red.Get(fctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			fmt.Printf("KycByIdNumber key: %s not fund in redis %v \n", key, err)

			return mk, nil
		}

		return mk, errors.New("redis err")
	}

	err = cbor.Unmarshal(payload, &mk)
	if err != nil {
		fmt.Printf("KycByIdNumber Unmarshal err %v \n", err)

		return mk, errors.New("cbor unmarshal failure")
	}

	return mk, nil
}

func KycFindOne(db *sql.DB, uid string) (MemberKyc, error) {
	var (
		mk MemberKyc
		t  = b.Table(db, GetTableName(TableMembersKyc)).Debug()
	)
	uidInt, err1 := strconv.ParseInt(uid, 10, 64)
	if err1 != nil {
		return MemberKyc{}, err1
	}
	n, err := t.Where(b.Eq("uid", uidInt)).Select(&mk)
	if err != nil {
		fmt.Printf("KycFindOne db select err %v \n", err)

		return mk, errors.New("db err")
	}

	if n == 0 {
		return mk, errors.New("kyc not exist")
	}

	return mk, nil
}

func KycInsert(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, mk MemberKyc) (MemberKyc, error) {

	var (
		err error
		t   = b.Table(db, GetTableName(TableMembersKyc)).Debug()
	)

	argsByte, _ := helper.JsonMarshal(mk)
	fmt.Printf("KycInsert fd：%s \n", string(argsByte))

	modIdNumber, err := KycByIdNumber(fctx, db, red, mk.IdType, mk.IdNumber)
	if err != nil && !errors.Is(err, redis.Nil) {
		fmt.Printf("KycInsert KycByIdNumber err %s, args：%s \n", err.Error(), string(argsByte))

		return mk, errors.New("get kyc failure")
	}

	if modIdNumber.Uid != "" {
		return mk, errors.New("kyc already exist")
	}

	modUid, err := KycDetail(fctx, db, red, mk.Uid)
	if err != nil && !errors.Is(err, redis.Nil) {
		fmt.Printf("KycInsert KycDetail err %s, args：%s \n", err.Error(), string(argsByte))

		return mk, err
	}

	if modUid.Uid != "" {
		return mk, errors.New("kyc already exist")
	}

	member, err := MemberFindOne(db, mk.Uid)
	if err != nil {
		fmt.Printf("KycInsert MemberFindOne err %s, args：%s \n", err.Error(), string(argsByte))

		return mk, err
	}

	if len(member.Uid) > 0 {
		mk.Source = member.Source
		mk.Nickname = member.NickName
		mk.Username = member.Username
		mk.RegCreatedAt = int(member.CreatedAt)
		mk.RegIp = member.RegIp
	}

	ts := fctx.Time().UnixMilli()

	mk.CreatedAt = ts
	mk.UpdatedAt = ts

	_, err = t.Debug().Insert(&mk)
	if err != nil {
		fmt.Printf("KycInsert:t.Debug().Insert(&m) err %s, args：%s \n", err.Error(), string(argsByte))

		return mk, errors.New("db err")
	}
	if mk.KycStatus == 5 || mk.KycStatus == 7 {
		err = KycFlushOne(db, red, mk.Uid)
		if err != nil {
			fmt.Println("KycInsert:KycFlushOne err:", err.Error())

			return mk, errors.New("db err")
		}
	}

	return mk, nil
}

func MemberRuleByKycStatus(fctx *fasthttp.RequestCtx, db *sql.DB, red *redis.ClusterClient, uid string) (KycStateRule, error) {

	var resp KycStateRule
	mk, err := KycDetail(fctx, db, red, uid)
	if err != nil && !errors.Is(err, redis.Nil) {
		return resp, err
	}

	//2、各个会员账号(KYC)状态的操作限制 （seven，wesley，于飞）
	//1）Basic Account：可以浏览网站页面、修改username、修改login password，不允许充值、进入游戏、提款。
	//2）Basic KYC：72小时之内可以充值、进入游戏，不可以提款。
	//3）Fully KYC：无限制
	//4）Frozen：可以登录、查看充值记录、下注记录、活动领取记录、KYC信息提交，不可提款、进入游戏，只有在全部KYC信息提交并通过审核后才可以解除Froze状态，变为Fully KYC
	//5）Block：不可登录，在登录页面弹窗提示：您的账号由于违反PAGCOR规则或本站规则，已被管理员BLock，如有疑问请立即联系客服
	//6）Test Account：权限和Fully KYC一样，无限制(本次不做)

	switch mk.KycStatus {
	case 1:
		resp.Login = true
		resp.ChangePwd = true
		resp.ChangeUname = true
	case 2:
		resp.Login = true
		resp.ChangePwd = true
		resp.ChangeUname = true
		resp.Deposit = true
		resp.Game = true
	case 3:
		resp.Login = true
		resp.ChangePwd = true
		resp.ChangeUname = true
		resp.Deposit = true
		resp.Withdraw = true
		resp.Game = true
	case 4:
		resp.Login = true
	case 5:
		//无权限
	}

	return resp, nil
}

// InsertKyc 事务添加kyc
func InsertKyc(tx *sql.Tx, m Member) (int, error) {

	ts := time.Now().UnixMilli()

	tmk := b.Table(tx, "fb_members_kyc")
	kyc := MemberKyc{
		Uid:                 m.Uid,
		CreatedAt:           ts,
		UpdatedAt:           ts,
		Phone:               m.Phone,
		FirstName:           "",
		MiddleName:          "",
		LastName:            "",
		Birthday:            m.Birthday,
		CountryCode:         m.CountryCode,
		NearestBranch:       "",
		IdType:              "",
		IdNumber:            "",
		Gender:              m.Gender,
		Attachments:         "",
		ExtraDetails:        "",
		PlaceOfBirth:        "",
		Nationality:         "",
		CurrentAddress:      "",
		PermanentAddress:    "",
		NatureOfWork:        "",
		SourceOfIncome:      "",
		Occupation:          "",
		Tokens:              "",
		BlacklistStatus:     0,
		Issue:               "",
		IssueMsg:            "",
		IssueFields:         "",
		Status:              KycStrPending,
		Comment:             "",
		Reviewer:            "",
		ReviewTimes:         0,
		OcrStatus:           0,
		Ocr:                 "",
		ExternalInformation: "",
		Version:             "",
		Source:              "",
		Nickname:            m.NickName,
		Username:            m.Username,
		RegCreatedAt:        int(m.CreatedAt),
		RegIp:               m.RegIp,
		KycStatus:           KycPending,
		Sid:                 m.Sid,
	}
	return tmk.Insert(&kyc)
}

// GenerateKYCHash 生成KYC信息的哈希值
func GenerateKYCHash(firstName, middleName, lastName, birthday, gender string) string {

	firstName = strings.TrimSpace(strings.ToLower(firstName))
	middleName = strings.TrimSpace(strings.ToLower(middleName))
	lastName = strings.TrimSpace(strings.ToLower(lastName))

	// 将五个字段连接成一个字符串，用分隔符分隔以避免混淆
	data := fmt.Sprintf("%s|%s|%s|%s|%s", firstName, middleName, lastName, birthday, gender)

	// 计算MD5哈希值
	hash := md5.Sum([]byte(data))

	// 返回十六进制格式的哈希值
	return fmt.Sprintf("%x", hash)
}

// 获取ekyc的token
func GetEKycToken() (token string, err error) {
	var result TokenResponse

	url := fmt.Sprintf("%s/openapi/auth/ticket/v1/generate-token", cfg.EKyc.BaseUrl)
	header := map[string]string{
		"Content-Type": "application/json",
	}

	timestamp := time.Now().UnixMilli()
	signature := computeSignature(cfg.EKyc.AccessKey, cfg.EKyc.SecretKey, timestamp)
	data := TokenRequest{
		AccessKey:    cfg.EKyc.AccessKey,
		Signature:    signature,
		Timestamp:    timestamp,
		PeriodSecond: 86400, // Token 有效期（秒）
	}
	jsonData, err := helper.JsonMarshal(data)
	if err != nil {
		return "", err
	}

	body, statusCode, err := helper.HttpDoTimeout(jsonData, "POST", url, header, 10*time.Second)
	if err != nil {
		return
	}
	if statusCode != 200 {
		return "", fmt.Errorf("code %d error", statusCode)
	}

	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Printf("解析 JSON 失败: %v\n", err)
		return "", err
	}

	if result.Code == "SUCCESS" {
		return result.Data.Token, nil
	} else {
		return "", fmt.Errorf("%v", result.Message)
	}

}

func computeSignature(accessKey, secretKey string, timestamp int64) string {

	combined := accessKey + secretKey + fmt.Sprintf("%v", timestamp)
	// 2. 计算 SHA-256 哈希值
	hash := sha256.Sum256([]byte(combined))

	// 3. 转为 16 进制字符串输出
	return hex.EncodeToString(hash[:])
}

func SignatureCheck(fctx *fasthttp.RequestCtx, requestBody []byte) (bool, error) {
	timestampStr := string(fctx.Request.Header.Peek("aai-timestamp"))
	//nonce := string(fctx.Request.Header.Peek("aai-nonce"))
	receivedSig := string(fctx.Request.Header.Peek("aai-signature"))

	// --- 步骤 2: 验证时间戳 ---
	timestampMs, err := strconv.ParseInt(timestampStr, 10, 64)
	if err != nil {
		fmt.Println("signatureCheck === Invalid timestamp format")
		return false, fmt.Errorf("Invalid timestamp format")
	}

	requestTime := time.Unix(timestampMs, 0)
	now := time.Now()

	// 允许 5 分钟的误差
	if requestTime.Before(now.Add(-5*time.Minute)) || requestTime.After(now.Add(5*time.Minute)) {
		fmt.Println("signatureCheck === 时间过期", requestTime)
		return false, fmt.Errorf("Request Expired")
	}

	// --- 步骤 3: 验证随机数 (Nonce) ---
	/*if _, loaded := nonceCache.LoadOrStore(nonce, true); loaded {
		http.Error(w, "Replay attack detected (duplicate nonce)", http.StatusUnauthorized)
		return
	}*/

	// --- 步骤 4: 重新计算签名 ---
	key, err := base64.StdEncoding.DecodeString(cfg.EKyc.WebbookSecret)
	if err != nil {
		return false, fmt.Errorf("")
	}

	// 计算 HMAC-SHA256 签名
	h := hmac.New(sha256.New, key)
	h.Write(requestBody)
	expected := h.Sum(nil)

	// 转为 Base64 字符串
	expectedB64 := base64.StdEncoding.EncodeToString(expected)
	fmt.Println("new, old", expectedB64, receivedSig)

	// 使用恒定时间比较防止时序攻击
	return hmac.Equal([]byte(expectedB64), []byte(receivedSig)), nil
}

func GetEkycResult(db *sql.DB, signatureId string) (EkycResult, error) {

	var re EkycResult

	apiUrl := fmt.Sprintf("%s/intl/openapi/identity-risk/idvs-h5/ekyc/v1/get-result", cfg.EKyc.BaseUrl)

	token, err := GetEKycToken()
	if err != nil {
		return re, err
	}
	header := map[string]string{
		"Content-Type":   "application/json",
		"X-ACCESS-TOKEN": token,
	}

	requestBody := map[string]interface{}{
		"signatureId":     signatureId,
		"returnImageType": "BASE64",
	}

	jsonBody, _ := json.Marshal(requestBody)
	body, statusCode, err := helper.HttpDoTimeout(jsonBody, "POST", apiUrl, header, 10*time.Second)
	if err != nil {
		return re, err
	}
	if statusCode != 200 {
		return re, fmt.Errorf("GetEkycResult code %d error", statusCode)
	}

	if err := json.Unmarshal(body, &re); err != nil {
		fmt.Printf("EkycUrl -- 解析 JSON 失败: %v\n", err)
		return re, err
	}
	if re.Code != "SUCCESS" {
		return re, fmt.Errorf("%s", re.Message)
	}

	return re, nil
}

func InsertEkycLog(db *sql.DB, action, remark, name, uid string, before int64, after int) error {

	data := MembersEkycLog{
		Id:          helper.GenId(),
		Action:      action,
		Before:      before,
		After:       after,
		Remark:      remark,
		Uid:         uid,
		CreatedAt:   time.Now().UnixMilli(),
		CreatedName: name,
	}

	_, err := b.Table(db, "fb_members_ekyc_log").Insert(&data)
	return err
}
