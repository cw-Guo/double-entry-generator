package bofa

import (
	"strings"

	"github.com/deb-sig/double-entry-generator/v2/pkg/config"
	"github.com/deb-sig/double-entry-generator/v2/pkg/ir"
	"github.com/deb-sig/double-entry-generator/v2/pkg/util"
)

type Bofa struct {
}

func (bofa Bofa) GetAllCandidateAccounts(cfg *config.Config) map[string]bool {
	uniqMap := make(map[string]bool)
	if cfg.Bofa == nil || len(cfg.Bofa.Rules) == 0 {
		return uniqMap
	}

	for _, rule := range cfg.Bofa.Rules {
		if rule.MethodAccount != nil {
			uniqMap[*rule.MethodAccount] = true
		}
		if rule.TargetAccount != nil {
			uniqMap[*rule.TargetAccount] = true
		}
	}
	uniqMap[cfg.DefaultPlusAccount] = true
	uniqMap[cfg.DefaultMinusAccount] = true
	return uniqMap
}

// GetAccountsAndTags returns the accounts and tags for an order.
func (bofa Bofa) GetAccountsAndTags(order *ir.Order, cfg *config.Config, target, provider string) (bool, string, string, map[ir.Account]string, []string) {
	var tags = make([]string, 0)
	ignore := false

	if cfg.Bofa == nil || len(cfg.Bofa.Rules) == 0 {
		return ignore, cfg.DefaultMinusAccount, cfg.DefaultPlusAccount, nil, nil
	}

	resMinus := cfg.DefaultMinusAccount
	resPlus := cfg.DefaultPlusAccount
	cashAccount := cfg.DefaultCashAccount

	if order.Type == ir.TypeRecv {
		resPlus = cashAccount
	} else {
		resMinus = cashAccount
	}

	if order.OrderType == ir.OrderTypeBalanceAssertion {
		return ignore, cashAccount, cashAccount, nil, nil
	}

	for _, rule := range cfg.Bofa.Rules {
		match := true

		// get separator
		sep := ","
		if rule.Separator != nil {
			sep = *rule.Separator
		}

		matchFunc := util.SplitFindContains
		if rule.FullMatch {
			matchFunc = util.SplitFindEquals
		}

		if rule.Item != nil {
			match = matchFunc(*rule.Item, order.Item, sep, match)
		}
		if rule.Type != nil {
			match = matchFunc(*rule.Type, order.TypeOriginal, sep, match)
		}

		if match {
			if rule.Ignore {
				ignore = true
				break
			}
			// Support multiple matches, like one rule matches the minus account, the other rule matches the plus account.
			if rule.TargetAccount != nil {
				if order.Type == ir.TypeRecv {
					resMinus = *rule.TargetAccount
				} else {
					resPlus = *rule.TargetAccount
				}
			}
			if rule.Tag != nil {
				tags = strings.Split(*rule.Tag, sep)
			}
		}
	}
	return ignore, resMinus, resPlus, nil, tags
}
