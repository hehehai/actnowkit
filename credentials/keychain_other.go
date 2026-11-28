//go:build !windows

package credentials

func (k Keychain) get(account string) (string, error) {
	return k.getViaSecurity(account)
}

func (k Keychain) set(account, label, secret string) error {
	return k.setViaSecurity(account, label, secret)
}

func (k Keychain) delete(account string) error {
	return k.deleteViaSecurity(account)
}
