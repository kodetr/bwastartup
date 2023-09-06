package campaign

type CampaignFormatter struct {
	ID               int    `json:"id"`
	UserID           int    `json:"user_id"`
	Name             string `json:"name"`
	ShortDescription string `json:"short_description"`
	ImageURL         string `json:"image_url"`
	GoalAmount       int    `json:"goal_amount"`
	CurrentAmount    int    `json:"current_amount"`
	Slug             string `json:"slug"`
}

func FormatCampaign(campaign Campaign) CampaignFormatter {
	campaignFormater := CampaignFormatter{}
	campaignFormater.ID = campaign.ID
	campaignFormater.UserID = campaign.UserID
	campaignFormater.Name = campaign.Name
	campaignFormater.ShortDescription = campaign.ShortDescription
	campaignFormater.GoalAmount = campaign.GoalAmount
	campaignFormater.CurrentAmount = campaign.CurrentAmount
	campaignFormater.Slug = campaign.Slug
	campaignFormater.ImageURL = ""

	if len(campaign.CampaignImage) > 0 {
		campaignFormater.ImageURL = campaign.CampaignImage[0].FileName
	}

	return campaignFormater
}

// mengubah supaya struktur json tidak array dalam array,  digabung jadi satu
func FormatCampaigns(campaigns []Campaign) []CampaignFormatter {
	if len(campaigns) == 0 {
		return []CampaignFormatter{}
	}

	var campaignsFormater []CampaignFormatter

	for _, campaign := range campaigns {
		campaignFormater := FormatCampaign(campaign)
		// append : tumpuk
		campaignsFormater = append(campaignsFormater, campaignFormater)
	}

	return campaignsFormater
}
