package ddns

import (
	"ddns-rcermeno/internal/service/dns"
	"ddns-rcermeno/internal/service/store"
)

func UpdateIp(host string, ip string) error {

	if dns := store.DnsRecordGetById(host); dns != nil {
		if dns.Ip == ip {
			return nil
		}
	}

	// Route 53 goes first: if it fails, nothing is saved and the next call retries
	err := dns.UpdateRecordSet(host, ip)

	if err != nil {
		return err
	}

	err = store.DnsRecordUpdate(host, ip)

	if err != nil {
		return err
	}

	return nil

}
