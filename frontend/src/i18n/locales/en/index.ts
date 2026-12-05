import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import channelMonitorV3 from './channelMonitorV3'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'
import checkin from './checkin'
import smartRouting from './smartRouting'
import helpCenter from './helpCenter'
import supportTickets from './supportTickets'
import supportTicketOps from './supportTicketOps'
import lottery from './lottery'
import qqCommunity from './qqCommunity'
import matureProviders from './matureProviders'
import accountPerformance from './accountPerformance'
import upstreamEntities from './upstreamEntities'
import accountOps from './accountOps'
import autoConfig from './autoConfig'
import qualityOps from './qualityOps'
import coupon from './coupon'
import qqbot from './qqbot'
import pelicanTests from './pelicanTests'

export default {
  pelicanShowcase: { duration: 'Duration', reasoning: 'Reasoning effort' },
  matureProviders,
  accountOps,
  autoConfig,
  qualityOps,
  coupon,
  ...qqbot,
  pelicanTests,
  accountPerformance,
  upstreamEntities,
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...channelMonitorV3,
  ...batchImage,
  admin,
  ...misc,
  ...checkin,
  ...smartRouting,
  ...helpCenter,
  ...supportTickets,
  ...supportTicketOps,
  ...lottery,
  ...qqCommunity,
}
