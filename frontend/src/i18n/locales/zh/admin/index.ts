import overview from './overview'
import harvestFlow from './harvestFlow'
import safetyPromptAudit from './safetyPromptAudit'
import requestCapture from './requestCapture'
import groupCacheTest from './groupCacheTest'
import channels from './channels'
import accounts from './accounts'
import resources from './resources'
import ops from './ops'
import settings from './settings'
import audit from './audit'
import promptAudit from './promptAudit'
import authIPBan from './authIPBan'
import registrationProtection from './registrationProtection'
import checkin from './checkin'
import emailBroadcasts from './emailBroadcasts'
import plugins from './plugins'
import helpDocuments from './helpDocuments'

export default {
  ...harvestFlow,
  ...safetyPromptAudit,
  ...requestCapture,
  ...groupCacheTest,
  ...overview,
  ...channels,
  ...accounts,
  ...resources,
  ...ops,
  ...settings,
  ...audit,
  ...promptAudit,
  ...authIPBan,
  ...registrationProtection,
  ...checkin,
  ...emailBroadcasts,
  ...plugins,
  ...helpDocuments,
}
