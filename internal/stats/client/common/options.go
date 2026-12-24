package common

import (
	"fmt"

	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/glossary"
	"github.com/cufee/aftermath/internal/logic"
	common "github.com/cufee/aftermath/internal/render/common"
	"github.com/cufee/aftermath/internal/stats/fetch/v1"
	prepare "github.com/cufee/aftermath/internal/stats/prepare/common/v1"
	"golang.org/x/text/language"
)

type requestOptions struct {
	snapshotType models.SnapshotType
	referenceID  string
	footerText   []string
	withWN8      bool
	withoutClan  bool
	VehicleIDs   []string
	RequesterID  string
}

func (o requestOptions) ReferenceID() string {
	return o.referenceID
}

type RequestOption func(o *requestOptions)
type RequestOptions []RequestOption

func (o RequestOptions) Options() requestOptions {
	var opts requestOptions
	for _, apply := range o {
		apply(&opts)
	}
	return opts
}

func WithWN8() RequestOption {
	return func(o *requestOptions) { o.withWN8 = true }
}
func WithoutClan() RequestOption {
	return func(o *requestOptions) { o.withoutClan = true }
}
func WithVehicleIDs(vid ...string) RequestOption {
	return func(o *requestOptions) { o.VehicleIDs = vid }
}
func WithReferenceID(refID string) RequestOption {
	return func(o *requestOptions) { o.referenceID = refID }
}
func WithFooterText(text ...string) RequestOption {
	return func(o *requestOptions) { o.footerText = append(o.footerText, text...) }
}
func WithType(t models.SnapshotType) RequestOption {
	return func(o *requestOptions) { o.snapshotType = t }
}
func WithRequester(userID string) RequestOption {
	return func(o *requestOptions) { o.RequesterID = userID }
}

func (o requestOptions) RenderOpts(printer func(string) string, locale language.Tag) common.Options {
	if len(o.VehicleIDs) == 1 {
		if vehicle, ok := glossary.GetVehicleFromCache(locale, o.VehicleIDs[0]); ok {
			o.footerText = append(o.footerText, fmt.Sprintf("%s %s", logic.IntToRoman(vehicle.Tier), vehicle.Name(locale)))
		}
	}
	return common.Options{VehicleIDs: o.VehicleIDs, FooterText: o.footerText, Printer: printer}
}

func (o requestOptions) PrepareOpts(printer func(string) string, locale language.Tag) []prepare.Option {
	var popts []prepare.Option
	popts = append(popts, prepare.WithPrinter(printer, locale))
	if o.VehicleIDs != nil {
		popts = append(popts, prepare.WithVehicleIDs(o.VehicleIDs...))
	}
	return popts
}

func (o requestOptions) FetchOpts() []fetch.StatsOption {
	var opts []fetch.StatsOption
	if o.snapshotType != "" {
		opts = append(opts, fetch.WithType(o.snapshotType))
	}
	if o.referenceID != "" {
		opts = append(opts, fetch.WithReferenceID(o.referenceID))
	}
	if o.withWN8 {
		opts = append(opts, fetch.WithWN8())
	}
	if o.withoutClan {
		opts = append(opts, fetch.WithoutClan())
	}
	if o.VehicleIDs != nil {
		opts = append(opts, fetch.WithVehicleIDs(o.VehicleIDs...))
	}
	return opts
}
