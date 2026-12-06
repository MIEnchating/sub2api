import astraGateway from './astraGateway'
import harvestFlow from './harvestFlow'
import overview from './overview'
import channels from './channels'
import accounts from './accounts'
import resources from './resources'
import ops from './ops'
import settings from './settings'
import audit from './audit'
import promptAudit from './promptAudit'
import plugins from './plugins'
import moderationUsers from './moderationUsers'
import groupCacheTest from './groupCacheTest'
import requestCapture from './requestCapture'
import safetyPromptAudit from './safetyPromptAudit'
const messages = {
  ...astraGateway,
  ...harvestFlow,
  ...overview,
  ...channels,
  ...accounts,
  ...resources,
  ...ops,
  ...settings,
  ...audit,
  ...promptAudit,
  ...plugins,
  ...moderationUsers,
  ...groupCacheTest,
  ...requestCapture,
  ...safetyPromptAudit,
}

import siteTheme from '@/components/admin/theme/siteTheme.zh'
export default {...messages,settings:{...messages.settings,siteTheme}}
